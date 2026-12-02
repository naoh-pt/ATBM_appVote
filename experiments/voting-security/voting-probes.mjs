import assert from 'node:assert/strict';
import {
    constants, createDecipheriv, createHash, generateKeyPairSync, privateDecrypt, randomBytes,
} from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { readFileSync, unlinkSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const runtime = resolve(process.env.POC_RUNTIME ?? '.poc-runtime');
const requireProbe = createRequire(resolve(runtime, 'package.json'));
const { RSABSSA } = await import(pathToFileURL(requireProbe.resolve('@cloudflare/blindrsa-ts')));
const { encodeCanonical } = requireProbe('cbor');
const suite = RSABSSA.SHA384.PSS.Randomized();
const algorithm = { name: 'RSA-PSS', hash: 'SHA-384' };
const mode = process.argv[2];
const adb = resolve(process.env.LOCALAPPDATA, 'Android/Sdk/platform-tools/adb.exe');
const adbTarget = ['-s', process.env.POC_ADB_SERIAL ?? 'emulator-5554'];

function b64(bytes) { return Buffer.from(bytes).toString('base64'); }
function bytes(encoded) { return Buffer.from(encoded, 'base64'); }
function hash(data) { return createHash('sha256').update(data).digest(); }

async function importPublic(spki) {
    return crypto.subtle.importKey('spki', spki, algorithm, true, ['verify']);
}

function circlSign(blinded, privateKey) {
    const options = { encoding: 'utf8', input: JSON.stringify({ blinded: b64(blinded), ...privateKey }) };
    return bytes(execFileSync(resolve(runtime, 'circl-sign.exe'), options).trim());
}

function onAndroid(operation, publicKey, message, signatureOrPlaintext) {
    return execFileSync(adb, [...adbTarget, 'shell',
        'CLASSPATH=/data/local/tmp/secure-vote-probe.dex', 'app_process', '/system/bin',
        'AndroidProbe', operation, ...[publicKey, message, signatureOrPlaintext].map(b64)],
    { encoding: 'utf8' }).trim().split(/\r?\n/);
}

function rustOnAndroid(operation, statePath, ...fields) {
    const input = fields.map((field) => Buffer.from(field).toString('hex')).join('\n') + '\n';
    const result = execFileSync(adb, [...adbTarget, 'shell', '-T',
        '/data/local/tmp/secure-vote-blind-probe', operation, statePath],
    { encoding: 'utf8', input });
    return Object.fromEntries(result.trim().split(/\r?\n/).map((line) => {
        const [name, hex] = line.split(' ');
        return [name, Buffer.from(hex, 'hex')];
    }));
}

async function finalize(state, reply) {
    return suite.finalize(
        await importPublic(bytes(state.spki)),
        Uint8Array.from(bytes(state.prepared)), Uint8Array.from(bytes(reply)), Uint8Array.from(bytes(state.inv)),
    );
}

if (mode === 'restart-client') {
    const state = JSON.parse(readFileSync(process.argv[3], 'utf8'));
    const sig = await finalize(state, readFileSync(0, 'utf8'));
    process.stdout.write(b64(sig));
} else {
    const vectorSection = readFileSync(resolve(runtime, 'rfc9474.txt'), 'utf8')
        .split(/^A\.1\.\s/m)[1].split(/^A\.2\.\s/m)[0].replaceAll('\r', '');
    const vector = Object.fromEntries([...vectorSection.matchAll(
        /^   (\w+) = ([a-f0-9]+$(?:\n   [a-f0-9]+$)*)/gm,
    )].map(([, key, hex]) => [key, Buffer.from(hex.replace(/\s/g, ''), 'hex')]));
    const vectorKey = await crypto.subtle.importKey('jwk', {
        kty: 'RSA', n: vector.n.toString('base64url'), e: vector.e.toString('base64url'),
    }, algorithm, true, ['verify']);
    const vectorSpki = Buffer.from(await crypto.subtle.exportKey('spki', vectorKey));
    const vectorSig = await suite.finalize(vectorKey,
        ...[vector.prepared_msg, vector.blind_sig, vector.inv].map((field) => Uint8Array.from(field)));
    assert.deepEqual(Buffer.from(vectorSig), vector.sig);
    assert.deepEqual(onAndroid('verify', vectorSpki, vector.prepared_msg, vector.sig), ['true']);
    assert.deepEqual(circlSign(vector.blinded_msg, {
        p: b64(vector.p), q: b64(vector.q), n: b64(vector.n), d: b64(vector.d),
    }), vector.blind_sig);
    console.log('P2-A1 PASS: CIRCL signs expected bytes, JS finalizes expected bytes, Android PSS verifies');

    const tally = generateKeyPairSync('rsa', { modulusLength: 3072 });
    const tallySpki = tally.publicKey.export({ type: 'spki', format: 'der' });
    const eid = randomBytes(16);
    const candidate = randomBytes(16);
    const manifestHash = hash(Buffer.from('synthetic manifest for P3'));
    const kid = hash(tallySpki);
    const aad = encodeCanonical(['SV-ballot', 1, eid, manifestHash, kid]);
    const plaintext = encodeCanonical([1, eid, candidate]);
    const [wrapped, iv, sealed] = onAndroid('encrypt', tallySpki, aad, plaintext).map(bytes);
    assert.equal(wrapped.length, 384);
    assert.equal(iv.length, 12);
    const ciphertext = sealed.subarray(0, -16);
    const tag = sealed.subarray(-16);
    function open(privateKey, context, authTag) {
        const key = privateDecrypt({
            key: privateKey, padding: constants.RSA_PKCS1_OAEP_PADDING, oaepHash: 'sha256',
        }, wrapped);
        try {
            const gcm = createDecipheriv('aes-256-gcm', key, iv);
            gcm.setAAD(context);
            gcm.setAuthTag(authTag);
            return Buffer.concat([gcm.update(ciphertext), gcm.final()]);
        } finally {
            key.fill(0);
        }
    }
    assert.deepEqual(open(tally.privateKey, aad, tag), plaintext);
    const flip = (data) => Buffer.from(data.map((value, index) => index === 0 ? value ^ 1 : value));
    assert.throws(() => open(tally.privateKey, flip(aad), tag));
    assert.throws(() => open(tally.privateKey, aad, flip(tag)));
    assert.throws(() => open(generateKeyPairSync('rsa', { modulusLength: 3072 }).privateKey, aad, tag));
    assert.throws(() => privateDecrypt({
        key: tally.privateKey, padding: constants.RSA_PKCS1_OAEP_PADDING, oaepHash: 'sha1',
    }, wrapped));
    function openInGo(fields) {
        return bytes(execFileSync(resolve(runtime, 'circl-sign.exe'), ['open-envelope'], {
            encoding: 'utf8', stdio: ['pipe', 'pipe', 'pipe'],
            input: JSON.stringify(Object.fromEntries(Object.entries(fields).map(([key, value]) => [key, b64(value)]))),
        }).trim());
    }
    const tallyRequest = {
        privateKey: tally.privateKey.export({ type: 'pkcs1', format: 'der' }), wrapped, iv, sealed, aad,
    };
    assert.deepEqual(openInGo(tallyRequest), plaintext);
    assert.throws(() => openInGo({ ...tallyRequest, aad: flip(aad) }), { status: 1 });
    assert.throws(() => openInGo({ ...tallyRequest, sealed: Buffer.concat([ciphertext, flip(tag)]) }), { status: 1 });
    const [wrongMgf] = onAndroid('encrypt-mgf1-sha1', tallySpki, aad, plaintext).map(bytes);
    assert.throws(() => openInGo({ ...tallyRequest, wrapped: wrongMgf }), { status: 1 });
    console.log('P3 PASS: Android API 35 encrypts; Go and Node open; modified AAD/tag, wrong key and wrong MGF1 rejected');

    const envelope = encodeCanonical([1, eid, manifestHash, kid, wrapped, iv, ciphertext, tag]);
    const issuer = generateKeyPairSync('rsa', { modulusLength: 3072 });
    const spki = issuer.publicKey.export({ type: 'spki', format: 'der' });
    const pub = await importPublic(spki);
    const serial = randomBytes(32);
    const right = encodeCanonical(['SV-right', 1, eid, manifestHash, hash(spki), serial, hash(envelope)]);
    const prepared = suite.prepare(right);
    const { blindedMsg, inv } = await suite.blind(pub, prepared);
    const statePath = resolve(runtime, 'pending-fixture.json');
    writeFileSync(statePath, JSON.stringify({
        spki: b64(spki), prepared: b64(prepared), blinded: b64(blindedMsg), inv: b64(inv),
    }), { flag: 'wx' });
    let signature;
    try {
        const reply = circlSign(blindedMsg, {
            privateKey: b64(issuer.privateKey.export({ type: 'pkcs1', format: 'der' })),
        });
        signature = bytes(execFileSync(process.execPath, [
            fileURLToPath(import.meta.url), 'restart-client', statePath,
        ], { input: b64(reply), encoding: 'utf8' }));
    } finally {
        unlinkSync(statePath);
    }
    assert.deepEqual(onAndroid('verify', spki, prepared, signature), ['true']);
    assert.deepEqual(onAndroid('verify', spki, flip(prepared), signature), ['false']);
    function matchesEnvelope(candidateEnvelope) {
        const expected = encodeCanonical([
            'SV-right', 1, eid, manifestHash, hash(spki), serial, hash(candidateEnvelope),
        ]);
        return Buffer.from(prepared).subarray(32).equals(expected);
    }
    assert(matchesEnvelope(envelope));
    assert(!matchesEnvelope(flip(envelope)));
    console.log('P2-NEW PASS: JS/CIRCL interop, subprocess restores blind state, Android rejects changed message');
    console.log('P3-BINDING PASS: changing encrypted envelope breaks its binding to the signed right');

    if (process.env.POC_RUST_ANDROID === '1') {
        const path = '/data/local/tmp/secure-vote-fixture-' + randomBytes(8).toString('hex');
        try {
            const firstProcess = rustOnAndroid('blind', path, spki, right);
            const privateKey = b64(issuer.privateKey.export({ type: 'pkcs1', format: 'der' }));
            const firstReply = circlSign(firstProcess.blinded, { privateKey });
            const restoredRequest = rustOnAndroid('request', path, spki, right);
            assert.deepEqual(restoredRequest.blinded, firstProcess.blinded);
            const secondReply = circlSign(restoredRequest.blinded, { privateKey });
            assert.deepEqual(secondReply, firstReply);
            const secondProcess = rustOnAndroid('finalize', path, spki, right, secondReply);
            const assembled = Buffer.concat([secondProcess.prefix, right]);
            assert.deepEqual(onAndroid('verify', spki, assembled, secondProcess.signature), ['true']);
            assert.deepEqual(onAndroid('verify', spki, flip(assembled), secondProcess.signature), ['false']);
            console.log('P2-RUST PASS: Android Rust blind, Go CIRCL sign, distinct Android process restores and finalizes');
        } finally {
            execFileSync(adb, [...adbTarget, 'shell', 'rm', '-f', path]);
        }
    }
}
