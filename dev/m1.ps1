param(
    [Parameter(Mandatory)]
    [ValidateSet('start', 'check', 'stop')]
    [string]$Action,
    [string]$Go,
    [string]$PostgresBin
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$runtime = Join-Path $repo '.m1-runtime'
$pgData = Join-Path $runtime 'pgdata'
$backend = Join-Path $runtime 'securevote.exe'
$localTool = Join-Path $runtime 'm1local.exe'
$domains = @('issuer', 'ballot')

function Invoke-Checked {
    param([string]$Executable, [string[]]$Argument)
    & $Executable @Argument
    if ($LASTEXITCODE -ne 0) {
        throw "$(Split-Path -Leaf $Executable) exited with code $LASTEXITCODE"
    }
}

function Get-ServiceProcess([string]$Domain) {
    $pidFile = Join-Path $runtime "$Domain.pid"
    if (!(Test-Path -LiteralPath $pidFile)) { return }
    $processId = 0
    if (![int]::TryParse((Get-Content -LiteralPath $pidFile -Raw).Trim(), [ref]$processId)) {
        throw "Invalid PID file for $Domain"
    }
    $running = Get-Process -Id $processId -ErrorAction SilentlyContinue
    if ($running -and $running.Path -eq $backend) { return $running }
}

function Stop-ServiceProcesses {
    foreach ($domain in $domains) {
        $running = Get-ServiceProcess $domain
        if ($running) {
            Stop-Process -InputObject $running
            $running.WaitForExit()
        }
    }
}

if ($Action -in @('start', 'stop')) {
    if (!$PostgresBin) {
        $pgCommand = Get-Command pg_ctl -ErrorAction SilentlyContinue
        $PostgresBin = if ($pgCommand) { Split-Path -Parent $pgCommand.Source } else {
            Join-Path $repo '.poc-runtime/node_modules/@embedded-postgres/windows-x64/native/bin'
        }
    }
    $pgControl = Join-Path $PostgresBin 'pg_ctl.exe'
    if (!(Test-Path -LiteralPath $pgControl)) { throw 'Set -PostgresBin to the PostgreSQL binary directory.' }
}

if ($Action -eq 'check') {
    Invoke-Checked $localTool @('check-db', $runtime)
    foreach ($domain in $domains) {
        $logFiles = @((Join-Path $runtime "$domain.out"), (Join-Path $runtime "$domain.err"))
        if (Select-String -LiteralPath $logFiles -SimpleMatch 'm1-identity-fixture' -Quiet) {
            throw "Unexpected identifying data in $domain logs"
        }
    }
    Write-Output 'LOG PASS: probe identity data was absent from both service logs'
    exit 0
}

if ($Action -eq 'stop') {
    Stop-ServiceProcesses
    if (!(Test-Path -LiteralPath (Join-Path $pgData 'PG_VERSION'))) { exit 0 }
    & $pgControl -D $pgData status
    if ($LASTEXITCODE -eq 0) {
        Invoke-Checked $pgControl @('-D', $pgData, '-m', 'fast', '-w', 'stop')
    } elseif ($LASTEXITCODE -ne 3) {
        throw "Could not inspect PostgreSQL status (exit $LASTEXITCODE)"
    }
    exit 0
}

if (!$Go) {
    $goCommand = Get-Command go -ErrorAction SilentlyContinue
    $Go = if ($goCommand) { $goCommand.Source } else { Join-Path $repo '.poc-runtime/go/bin/go.exe' }
}
if (!(Test-Path -LiteralPath $Go)) { throw 'Set -Go to go.exe (Go 1.26 or later).' }
foreach ($domain in $domains) {
    if (Get-ServiceProcess $domain) { throw 'M1 is already running. Run check or stop.' }
}
New-Item -ItemType Directory -Path $runtime -Force | Out-Null
if (!$env:GOCACHE) { $env:GOCACHE = Join-Path $runtime 'go-cache' }
if (!$env:GOPATH) { $env:GOPATH = Join-Path $runtime 'go-work' }
$env:GOTELEMETRY = 'off'
Invoke-Checked $Go @('-C', (Join-Path $repo 'backend'), 'build', '-o', $backend, './cmd/securevote')
Invoke-Checked $Go @('-C', (Join-Path $repo 'backend'), 'build', '-o', $localTool, './cmd/m1local')

$admin = Join-Path $runtime 'admin-password'
if (!(Test-Path -LiteralPath (Join-Path $pgData 'PG_VERSION'))) {
    $secret = New-Object byte[] 32
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($secret) } finally { $rng.Dispose() }
    $value = [System.BitConverter]::ToString($secret).Replace('-', '').ToLowerInvariant()
    [IO.File]::WriteAllText($admin, "$value" + [Environment]::NewLine, [Text.Encoding]::ASCII)
    Invoke-Checked (Join-Path $PostgresBin 'initdb.exe') @(
        '-D', $pgData, '-U', 'm1admin', '-A', 'scram-sha-256', '--pwfile', $admin,
        '--encoding=UTF8', '--locale=C'
    )
}
$startedDB = $false
try {
    & $pgControl -D $pgData status
    if ($LASTEXITCODE -eq 3) {
        $options = '-h 127.0.0.1 -p 55440 -c log_statement=none -c log_min_error_statement=panic -c log_parameter_max_length=0 -c log_parameter_max_length_on_error=0'
        Invoke-Checked $pgControl @('-D', $pgData, '-o', $options, '-l', (Join-Path $runtime 'postgres.log'), '-w', 'start')
        $startedDB = $true
    } elseif ($LASTEXITCODE -ne 0) {
        throw "Could not inspect PostgreSQL status (exit $LASTEXITCODE)"
    }
    Invoke-Checked $localTool @('init', $runtime)
    $raw = Join-Path $repo 'android/app/src/debug/res/raw'
    New-Item -ItemType Directory -Path $raw -Force | Out-Null
    Copy-Item -LiteralPath (Join-Path $runtime 'ca.pem') -Destination (Join-Path $raw 'm1_ca.pem')
    foreach ($domain in $domains) {
        $config = Join-Path $runtime "$domain.json"
        $start = @{
            FilePath = $backend
            ArgumentList = @('serve', ('"{0}"' -f $config))
            WindowStyle = 'Hidden'
            PassThru = $true
            RedirectStandardOutput = Join-Path $runtime "$domain.out"
            RedirectStandardError = Join-Path $runtime "$domain.err"
        }
        $instance = Start-Process @start
        Set-Content -LiteralPath (Join-Path $runtime "$domain.pid") -Value $instance.Id -Encoding Ascii
    }
    Invoke-Checked $localTool @('wait-ready', $runtime)
    Write-Output 'M1 HTTPS ready on loopback ports 8443 and 9443'
} catch {
    Stop-ServiceProcesses
    if ($startedDB) { & $pgControl -D $pgData -m fast -w stop | Out-Host }
    throw
}
