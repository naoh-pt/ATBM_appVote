# Secure Vote Android — bộ khởi đầu đề tài

## Tên đề tài

**Xây dựng hệ thống bỏ phiếu điện tử bảo mật trên thiết bị di động tích hợp xác thực đa yếu tố và sinh trắc học.**

Dự án này chứa hồ sơ thiết kế, PoC mật mã và mã nguồn M1 của nguyên mẫu Android. [Tiến độ](TASKS.md) ghi mốc đang triển khai và phần đã kiểm thử.

## Các tệp có sẵn

| Tệp | Vai trò |
| --- | --- |
| `AGENTS.md` | Chỉ dẫn làm việc cho Codex: đọc tài liệu nào, nghiên cứu thế nào, giới hạn giai đoạn và cách báo cáo. |
| `docs/project-brief.md` | Tên đề tài, mô tả chức năng, các cơ chế bảo mật dự kiến, phạm vi và ý tưởng thực nghiệm từ nội dung người dùng cung cấp. |
| `docs/design-first.md` | Yêu cầu của môn học về tích hợp bảo mật trong phân tích, thiết kế, sơ đồ, nghiên cứu phương án và báo cáo. |
| `TASKS.md` | Trạng thái hiện tại, các đầu việc nghiên cứu và điều kiện chuyển sang triển khai. |
| `README.md` | Hướng dẫn bắt đầu và cách sử dụng bộ tài liệu này. |

`AGENTS.md` mô tả **cách Codex làm việc**. `docs/project-brief.md` mô tả **dự án cần giải quyết điều gì**. `docs/design-first.md` mô tả **các yêu cầu phân tích và thiết kế của môn học**.

## Cách bắt đầu

1. Clone [repo ATBM_appVote](https://github.com/naoh-pt/ATBM_appVote) hoặc giải nén gói dự án.
2. Đặt thư mục dự án ở nơi thuận tiện trên máy. Ví dụ trên Windows: `D:\DoAn\secure-vote-android`.
3. Mở thư mục gốc của dự án trong Codex. Nếu dùng terminal, chuyển vào thư mục này trước khi chạy `codex`.
4. Đọc `docs/project-brief.md` và bổ sung thời hạn, số thành viên, kinh nghiệm công nghệ hoặc mẫu báo cáo của giảng viên nếu đã có. Các thông tin chưa có không cản trở việc bắt đầu nghiên cứu.
5. Giao Codex nhiệm vụ đầu tiên bên dưới.

Tên tệp hướng dẫn là **`AGENTS.md`**, viết hoa và có chữ **S**. Tránh lưu nhầm thành `agent.md` hoặc `AGENTS.md.txt`.

## Nhiệm vụ đầu tiên để gửi Codex

> Hãy đọc `AGENTS.md`, `docs/project-brief.md`, `docs/design-first.md` và `TASKS.md`.
>
> Thực hiện các đầu việc của giai đoạn nghiên cứu và thiết kế. Trước tiên hãy tóm tắt phạm vi và các điểm chưa rõ; tiếp đó nghiên cứu tài liệu chính thức, so sánh các phương án quan trọng và đề xuất kiến trúc phù hợp với đề tài.
>
> Tích hợp các yêu cầu bảo mật ngay trong use case, mô hình đe dọa, luồng nghiệp vụ, sơ đồ và thiết kế dữ liệu. Phân biệt yêu cầu đã chốt, cơ chế dự kiến và quyết định còn mở.
>
> Tạo các tài liệu nghiên cứu, phân tích, thiết kế, sơ đồ và kế hoạch kiểm thử theo `docs/design-first.md`. Nêu nguồn tham khảo, giả định, đánh đổi và các điểm chưa được xác minh. Tự xử lý các chi tiết trình bày thông thường và tập hợp những lựa chọn quan trọng ở cuối báo cáo.
>
> Nhiệm vụ hiện tại dừng ở hồ sơ nghiên cứu và phương án thiết kế có thể xem xét. Chưa viết mã nguồn chức năng, chưa khởi tạo ứng dụng Android/backend. Trình bày kết quả bằng tiếng Việt và cập nhật trạng thái thực tế trong `TASKS.md`.

## Hồ sơ M0 để xem xét

Đọc [thiết kế tổng hợp](docs/design.md) để xem kiến trúc, mô hình đe dọa, 9 sơ đồ và các quyết định còn mở. [Nghiên cứu](docs/research.md) ghi nguồn và so sánh các phương án. [Đặc tả nghiệp vụ](docs/requirements.md), [giao thức](docs/crypto-protocol.md) và [kế hoạch kiểm thử](docs/security-tests.md) mô tả điều kiện nghiệm thu từng bước. Trạng thái thực tế được ghi trong [TASKS.md](TASKS.md).

## Tài liệu về chỉ dẫn Codex

- [Custom instructions with AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
- [Codex CLI](https://learn.chatgpt.com/docs/codex/cli)

## Chạy M1 trên Windows

Cần Go 1.26 và các binary PostgreSQL gồm `initdb.exe`, `pg_ctl.exe`, Android Studio với JDK 17 trở lên, Android SDK 35 và một AVD. Script có thể dùng công cụ Go và PostgreSQL đã chuẩn bị trong `.poc-runtime`. Với máy cài riêng, truyền đường dẫn qua tham số `-Go` và `-PostgresBin`.

1. Từ thư mục gốc, khởi tạo cụm dữ liệu và chạy hai dịch vụ. Script tạo tài khoản riêng, nạp cuộc bầu chọn giả lập và đưa chứng chỉ CA **công khai** vào tài nguyên debug của Android.

   ```powershell
   .\dev\m1.ps1 -Action start
   .\dev\m1.ps1 -Action check
   ```

2. Mở thư mục `android/` trong Android Studio và chạy bản debug trên AVD API 35. Ứng dụng hiển thị **Bầu đại diện lớp** với hai ứng viên khi đọc được cùng cấu hình từ cả hai dịch vụ. Để build từ terminal, thiết lập `JAVA_HOME` và `ANDROID_HOME` theo vị trí JDK và Android SDK, rồi chạy `.\android\gradlew.bat -p android :app:assembleDebug`.
3. Khi dùng xong, chạy `.\dev\m1.ps1 -Action stop`. Dữ liệu thử cục bộ được giữ để có thể chạy lại.

| Thành phần | Địa chỉ từ máy phát triển | Địa chỉ từ Android Emulator |
|---|---|---|
| Danh tính/cấp quyền | `https://127.0.0.1:8443` | `https://10.0.2.2:8443` |
| Hòm phiếu | `https://127.0.0.1:9443` | `https://10.0.2.2:9443` |
| PostgreSQL cục bộ | `127.0.0.1:55440` | Truy cập thông qua API |

Hai API hỗ trợ `GET /healthz` và `GET /public/elections/demo-2026`. Bản debug tin CA cục bộ để kiểm chuỗi chứng chỉ và IP đúng máy chủ. Bản release dùng CA hệ thống và chờ cấu hình địa chỉ triển khai. Hai DB trong cùng cụm dùng xác thực SCRAM và tài khoản chỉ đọc riêng cho M1. Kết nối DB giới hạn vào loopback. Giả định người quản trị Windows và PostgreSQL được tin cậy trong môi trường này. Tệp chứng chỉ riêng, cấu hình chứa mật khẩu và dữ liệu nằm trong `.m1-runtime`. [Android Network Security Configuration](https://developer.android.com/privacy-and-security/security-config) · [Địa chỉ mạng của Android Emulator](https://developer.android.com/studio/run/emulator-networking-address) · [PostgreSQL SCRAM](https://www.postgresql.org/docs/current/auth-password.html)
