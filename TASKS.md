# Kế hoạch và trạng thái

## Giai đoạn hiện tại

**M1 hoàn tất trên môi trường cục bộ. Mốc tiếp theo là M2.**

**02/12/2026.** Theo yêu cầu bắt đầu M1, dùng Kotlin/Compose, Go, PostgreSQL và hai miền độc lập theo thiết kế làm nền. Chọn Rust 0.19.0 và CIRCL 1.6.5 làm cặp ứng viên cho mốc tích hợp chữ ký mù sau M1. Kết quả đã quan sát ở [biên bản PoC](docs/poc-results.md).

## M0 — Nghiên cứu và thiết kế

- [x] Chuẩn bị `AGENTS.md`, mô tả dự án và quy tắc thiết kế bảo mật từ đầu.
- [x] R01 — Đã tách yêu cầu, cơ chế dự kiến, giả định và điểm cần chốt trong [đặc tả](docs/requirements.md).
- [x] R02 — Đã đối chiếu Android, OWASP, IRTF/IETF, NIST, tài liệu thư viện, DB và công trình Helios. [Danh mục nguồn và giới hạn](docs/research.md).
- [x] R03 — Đã so sánh lựa chọn, công sức tương đối, giả định và tiêu chí kiểm chứng. [Bảng so sánh](docs/research.md).
- [x] A01 — Đã mô tả tiền/hậu điều kiện, quyền, kiểm tra, lỗi và nghiệm thu cho UC01–UC10. [Yêu cầu](docs/requirements.md).
- [x] A02 — Đã phân tích T01–T10, bên phải tin, khả năng kẻ tấn công và giới hạn. [Mô hình đe dọa](docs/design.md).
- [x] D01 — Đã thiết kế các miền, đường dữ liệu, quyền DB, log và lưu giữ. [Kiến trúc](docs/design.md).
- [x] D02 — Đã đặc tả byte ký/mã hóa, API, khóa, giao dịch và retry. [Giao thức đề xuất](docs/crypto-protocol.md).
- [x] D03 — Đã dựng, render và rà 9 hình, gồm 4 sequence. [Danh mục hình và diễn giải](docs/design.md).
- [x] D04 — Đã lập 5 ADR và đối chiếu chúng với D1–D9 cùng hợp đồng giao thức. [Danh mục ADR](docs/design.md).
- [x] V01 — Đã liên kết UC → T → S → ADR → sơ đồ → thành phần → ca thử → bằng chứng dự kiến. [18 ca kiểm thử](docs/security-tests.md).
- [x] P01 — Đã trình phương án, hệ quả của lựa chọn và các điểm phải chốt. [Bảng quyết định](docs/design.md#các-lựa-chọn-cần-chốt).
- [x] Người dùng đã chọn phạm vi bài nộp gồm nguyên mẫu Android, dữ liệu giả lập, một ứng viên mỗi phiếu, bước xác nhận cuối trước khi xin cấp quyền và giao diện quản trị tối giản.
- [x] Người dùng chấp nhận chính sách mất máy: nếu đã cấp quyền và cử tri mất gói phiếu trước khi nộp, hệ thống không cấp vé thay thế cho cuộc đó. Cử tri vẫn có thể khôi phục tài khoản.
- [x] Đã xác định Android 15 (API 35) cho PoC. AVD chạy thực tế là **VDevice_1 (Medium Phone, Google Play x86_64)**. Sinh trắc học chuyển sang đợt MFA sau.
- [x] Đã chạy P2–P4 ở phạm vi thành phần theo [kết quả thực tế](docs/poc-results.md).
- [ ] Phân công người ghi danh, quản trị cuộc và người kiểm phiếu. Duyệt [phương án đề xuất](docs/design.md#phương-án-khuyến-nghị-để-thử-trước) dựa trên bằng chứng PoC.
- [ ] Chốt giao thức và thư viện cấp quyền ẩn danh cùng các lựa chọn vận hành, kỹ thuật còn mở.
- [ ] Xác minh P1 ở đợt MFA. Kiểm lại P2–P4 khi có kho chờ Android, API, TLS, ingress và quy trình kiểm phiếu của sản phẩm.
- [x] Đã nhận yêu cầu triển khai M1 và ghi phương án nền.

## Thứ tự thực hiện M1

- [x] Khởi tạo dự án Android, dựng mã Go và PostgreSQL cục bộ.
- [x] Hai API HTTPS đã chạy, đọc cùng dữ liệu mẫu. Đã kiểm tra quyền đọc, từ chối truy cập chéo/ghi và lọc header bằng bộ kiểm chạy trên Windows.
- [x] Nạp cuộc giả lập `demo-2026` vào cả hai DB. Ứng dụng Android đọc và đối chiếu cấu hình qua hai HTTP client riêng.
- [x] Build debug và release bằng Gradle 8.13. Đã cài APK debug lên AVD `VDevice_1`, Medium Phone x86_64, Android 15/API 35. UI hiển thị **Bầu đại diện lớp**, hai ứng viên và trạng thái kết nối HTTPS với cả hai dịch vụ.
- [x] Kiểm tra lại bằng `.\dev\m1.ps1 -Action check`. Mỗi role đọc được DB của mình, bị từ chối ghi và truy cập chéo. Hòm trả 400 cho năm header định danh hoặc theo dõi đã thử. Mẫu định danh vắng trong hai log. HTTP rõ, sai tên chứng chỉ và CA không tin cậy đều bị từ chối trên máy phát triển.
- [x] Kiểm tra hai APK. CA cục bộ chỉ có trong debug. APK release dùng CA hệ thống, cấm HTTP rõ và đang chờ địa chỉ dịch vụ triển khai.

Kết quả M1 áp dụng cho hai tiến trình Go trên cùng máy phát triển và hai DB có role riêng trong cùng cụm PostgreSQL. AVD kiểm thử bản debug. Nghiệm thu tài khoản, MFA và luồng nộp phiếu thuộc các mốc sau. [Cách chạy lại](README.md#chạy-m1-trên-windows)

## Các thông tin còn cần bổ sung nếu có

- Thời hạn và số thành viên.
- Kinh nghiệm Android/backend của nhóm.
- Khi trở lại P1, ghi mẫu máy thật và khả năng sinh trắc quan sát được.
- Mẫu báo cáo, loại sơ đồ và thang điểm của giảng viên.
- Ràng buộc về ngôn ngữ, công nghệ hoặc môi trường triển khai.

Codex vẫn có thể bắt đầu nghiên cứu với các giả định được ghi rõ; không cần dừng toàn bộ công việc vì các thông tin này chưa có.

## Quyết định triển khai và các điểm còn mở

| Chủ đề | Trạng thái |
| --- | --- |
| Công nghệ Android/backend/database | Chọn Kotlin/Compose, Go và PostgreSQL cho M1. Android build với SDK 35 và Gradle 8.13. |
| Liên kết, mất và thu hồi máy | Đề xuất duyệt trực tiếp, một máy hoạt động, khóa dùng từng lần với sinh trắc mạnh. Chờ xác nhận máy thật và nhu cầu attestation. |
| Quyền ẩn danh | Đề xuất RFC 9474, ký mù quyền gắn H(E), khóa riêng theo cuộc. Rust 0.19.0 và CIRCL 1.6.5 đã liên thông và khôi phục được yêu cầu giữa hai tiến trình thử trên AVD. Còn kiểm JNI và kho chờ của ứng dụng. |
| Phân tách dữ liệu | M1 dùng hai origin HTTPS, hai tiến trình Go và hai DB trong một cụm cục bộ, với tài khoản DB riêng. Hạ tầng và người vận hành khi triển khai cần chốt. |
| Quản lý khóa và kiểm phiếu | Đề xuất người giữ khóa ngoại tuyến, biên bản độc lập, đối soát sau đóng. Chờ phân công người và thời hạn lưu. |
| Gửi lại và xử lý cạnh tranh | Đề xuất ràng buộc duy nhất và giao dịch tại từng miền để gửi lại đúng gói cũ. Cần kiểm thử khi mất phản hồi và có nhiều yêu cầu đồng thời. |
| Phiên và thu hồi | Đề xuất token opaque, xoay refresh, kiểm trạng thái ở server. Hạn access 5 phút, refresh tối đa 24 giờ cần chốt. |
| Pinning, root và hooking | TLS nền tảng, R8 và cảnh báo cục bộ là cơ sở. Chờ yêu cầu giảng viên về biến thể pinning, Play Integrity và thực nghiệm trên máy có can thiệp. |

## Điều kiện kết thúc M0

- Có các phương án cùng lý do lựa chọn, nguồn và đánh đổi.
- Mỗi nghiệp vụ quan trọng chứa kiểm soát bảo mật và các luồng lỗi cần thiết.
- Có mô hình đe dọa và giới hạn tuyên bố bảo mật.
- Sơ đồ, API, dữ liệu và quyền giữ khóa nhất quán.
- Mỗi yêu cầu bảo mật quan trọng có cách nghiệm thu.
- Những điểm chưa được xác minh được nêu rõ.
- Có phương án được chốt và yêu cầu chuyển sang triển khai trước khi viết mã sản phẩm.

## Lịch dự kiến từ M0 đến nộp bài

Khung 8 tuần tính từ lúc nhóm bắt đầu duyệt hồ sơ. Thời lượng là ước lượng để sắp thứ tự công việc, còn phụ thuộc hạn nộp, số thành viên, điện thoại và khả năng tích hợp thư viện. Tuần 1–2 thuộc M0. Chỉ thực hiện PoC khi được giao và chỉ bắt đầu M1 sau khi người dùng chốt phương án, giao triển khai.

| Thời điểm | Mốc và công việc | Đầu ra để xem xét cuối tuần |
|---|---|---|
| Tuần 1 | M0 · Duyệt thiết kế. Xác định máy thử, cách duyệt cử tri và đổi máy, người giữ khóa, hạ tầng tách miền, hạn nộp và tiêu chí giảng viên. Chọn phương án chữ ký mù để thử. | Danh sách thiết bị, người phụ trách, phương án đem thử và các điểm còn mở. |
| Tuần 2 | M0 · Thử P2 và P3 trên AVD Android 15/API 35 với trình thử ký và kiểm phiếu, rồi P4 với các kết nối DB độc lập. Kiểm cả khôi phục gói, gửi đồng thời và dấu hiệu lộ định danh qua header. | Vector và kết quả liên thông, số suất cấp và số phiếu ghi khi gửi lại, dữ liệu quan sát được ở bộ thử. [Biên bản thực tế](docs/poc-results.md). |
| Tuần 3 | M1 · Dựng ứng dụng, dịch vụ danh tính, hòm phiếu và hai kho dữ liệu theo thiết kế đã chọn. Thiết lập TLS, quyền truy cập, cấu hình log và dữ liệu bầu chọn giả lập. | Bản dựng chạy được, hai đường kết nối độc lập, quyền đọc kho dữ liệu đã được kiểm tra. |
| Tuần 4 | M2 · Làm đăng ký, duyệt tư cách, quyền theo vai trò, challenge một lần, quản lý và thu hồi phiên. Sắp lịch P1 và tích hợp sinh trắc sau phần bảo mật phiếu. | Kiểm tra quyền truy cập, từ chối challenge đã dùng và phiên bị thu hồi. Mốc nghiệm thu đăng nhập MFA và cấp vé từ tài khoản thực cần P1 và K02. |
| Tuần 5 | M3 · Làm quản trị cuộc, danh sách ứng viên, thời gian, đóng băng cấu hình và bàn giao khóa. Android hiển thị lựa chọn cuối, mã hóa phiếu, lưu gói chờ an toàn. | Điện thoại tạo được phong bì cho đúng cuộc, bộ kiểm ngoại tuyến mở được mẫu hợp lệ và phát hiện mẫu sai. |
| Tuần 6 | M4 · Tích hợp cấp quyền ẩn danh, nộp phiếu một lần, biên nhận và gửi lại. Thử cấp/nộp đồng thời, mất mạng, mất máy trước và sau cấp. | Với dữ liệu thử, cùng gói cho cùng biên nhận và chỉ một phiếu trong hòm. Demo trọn luồng cử tri sau khi tích hợp MFA. |
| Tuần 7 | M4–M5 · Đóng cuộc, chốt bản chụp, kiểm phiếu ngoại tuyến, phân loại phiếu lỗi và công bố. Kiểm tra quyền quản trị, log, backup và bản Android phát hành. | Tổng hợp lệ và không hợp lệ khớp số phiếu đã nhận. Ghi riêng phạm vi đã thử bằng dữ liệu giả lập và kết quả toàn luồng nếu MFA đã tích hợp. |
| Tuần 8 | M5–M6 · Sửa lỗi, chạy lại các ca bị ảnh hưởng, hoàn thiện ma trận K01–K18, diễn tập demo và đồng bộ báo cáo, sơ đồ với bản thực tế. | Bản demo, báo cáo, bảng kết quả phân biệt unit/emulator/máy thật, các ca chưa chạy và giới hạn bảo mật. |

Mỗi tuần triển khai đều thu bằng chứng cho nghiệp vụ vừa làm theo [kế hoạch kiểm thử](docs/security-tests.md). Dành phần thực nghiệm pinning hoặc Play Integrity nâng cao theo yêu cầu giảng viên và thời gian còn lại. Đề cương thử khả thi nằm trong [hồ sơ nghiên cứu](docs/research.md).
