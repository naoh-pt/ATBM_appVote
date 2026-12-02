# Bộ thử P2–P4

Chạy từ thư mục gốc dự án trên Windows. Các chương trình dùng dữ liệu giả và khóa sinh mới hoặc vector công khai. Máy chủ PostgreSQL và HTTP thử chỉ nghe loopback. Thư mục `.poc-runtime` chứa công cụ và dữ liệu tạm, không đưa vào bài nộp.

## Chuẩn bị

- Node.js 24.20.0. Cài đúng các phiên bản đã dùng bằng `npm install --prefix .poc-runtime --ignore-scripts --no-audit --no-fund @cloudflare/blindrsa-ts@0.4.6 cbor@11.0.1 pg@8.23.1 @embedded-postgres/windows-x64@19.0.0-beta.20`.
- Lưu [RFC 9474 dạng văn bản](https://www.rfc-editor.org/rfc/rfc9474.txt) thành `.poc-runtime/rfc9474.txt`.
- Dùng Go 1.26.8. Chạy `go -C experiments/voting-security/circl build -o ../../../.poc-runtime/circl-sign.exe .`.
- Khởi động một AVD Android 15, kiểm tra `adb devices -l`. Mặc định bộ điều phối chọn `emulator-5554`. Đặt `POC_ADB_SERIAL` nếu AVD có serial khác.

## Chạy P2 và P3

Dùng JBR của Android Studio và Android SDK theo đường dẫn cài đặt của máy. Biên dịch và đưa DEX của trình thử Java lên AVD.

```powershell
$sdk = "$env:LOCALAPPDATA/Android/Sdk"
$jbr = "C:/Program Files/Android/Android Studio/jbr/bin"
& "$jbr/javac.exe" --release 11 -d .poc-runtime experiments/voting-security/AndroidProbe.java
& "$jbr/java.exe" -cp "$sdk/build-tools/35.0.0/lib/d8.jar" com.android.tools.r8.D8 --min-api 30 --lib "$sdk/platforms/android-35/android.jar" --output .poc-runtime .poc-runtime/AndroidProbe.class
& "$sdk/platform-tools/adb.exe" -s emulator-5554 push .poc-runtime/classes.dex /data/local/tmp/secure-vote-probe.dex
node experiments/voting-security/voting-probes.mjs
```

Để bật phép thử Rust native, cài target `x86_64-linux-android` trong Rust, dùng NDK 28.2.13676358 hoặc cấu hình tương thích và biên dịch Cargo với linker NDK. Chọn bộ công cụ host có đủ thư viện liên kết. Cấu hình sau dựa trên Windows GNU và NDK có sẵn.

```powershell
$runtime = (Resolve-Path .poc-runtime).Path
$env:CARGO_TARGET_DIR = "$runtime/rust-target"
$env:CARGO_TARGET_X86_64_LINUX_ANDROID_LINKER = "$sdk/ndk/28.2.13676358/toolchains/llvm/prebuilt/windows-x86_64/bin/clang.exe"
$env:CARGO_TARGET_X86_64_LINUX_ANDROID_RUSTFLAGS = '-C link-arg=--target=x86_64-linux-android35'
cargo +stable-x86_64-pc-windows-gnu build --locked --manifest-path experiments/voting-security/rust/Cargo.toml --target x86_64-linux-android --release
& "$sdk/platform-tools/adb.exe" -s emulator-5554 push .poc-runtime/rust-target/x86_64-linux-android/release/android-blind-probe /data/local/tmp/secure-vote-blind-probe
& "$sdk/platform-tools/adb.exe" -s emulator-5554 shell chmod 700 /data/local/tmp/secure-vote-blind-probe
$env:POC_RUST_ANDROID = '1'
node experiments/voting-security/voting-probes.mjs
```

## Chạy P4

Tạo cụm thử mới bằng các binary trong gói PostgreSQL và dùng cổng riêng. Lệnh `initdb` chỉ chạy lần đầu với thư mục dữ liệu trống.

```powershell
$bin = (Resolve-Path .poc-runtime/node_modules/@embedded-postgres/windows-x64/native/bin).Path
& "$bin/initdb.exe" -D .poc-runtime/pgdata -U vote_test -A trust --encoding=UTF8 --locale=C
& "$bin/pg_ctl.exe" -D .poc-runtime/pgdata -l .poc-runtime/postgres.log -o '-h 127.0.0.1 -p 55439' -w start
node experiments/voting-security/postgres-probe.mjs
& "$bin/pg_ctl.exe" -D .poc-runtime/pgdata -m fast -w stop
```

Bộ thử tạo hai DB và hai vai trò tạm, sau đó dọn chúng. Chế độ `trust` chỉ dùng cho cụm thử cô lập. Giữ kết quả ở [biên bản PoC](../../docs/poc-results.md).
