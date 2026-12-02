# Mô tả đầu vào của đề tài

## 1. Tên đề tài

**Xây dựng hệ thống bỏ phiếu điện tử bảo mật trên thiết bị di động tích hợp xác thực đa yếu tố và sinh trắc học.**

## 2. Mục tiêu và trạng thái đầu vào

Đề tài tập trung vào an toàn và bảo mật ứng dụng di động Android trong bối cảnh bỏ phiếu điện tử. Các trọng tâm gồm bảo mật dữ liệu, xác thực người dùng, bảo mật mã nguồn, bảo mật giao tiếp mạng, bảo vệ phiên đăng nhập, tính bí mật và toàn vẹn của lá phiếu, bảo vệ quyền riêng tư của cử tri.

Tài liệu này tập hợp nội dung người dùng đã cung cấp, được chuẩn hóa định dạng để Codex nghiên cứu và phân tích. Các cơ chế dưới đây là **định hướng dự kiến**, cần được nghiên cứu, so sánh và cụ thể hóa thành thiết kế. Việc liệt kê tên cơ chế không đồng nghĩa đã lựa chọn đầy đủ giao thức, tham số, thư viện hoặc chứng minh bảo đảm an toàn.

Yêu cầu đã được người dùng nhấn mạnh: **các nghiệp vụ bảo mật phải được tích hợp ngay trong phân tích và thiết kế; thể hiện rõ trong báo cáo và các sơ đồ; nghiên cứu và có phương án trước khi viết mã chức năng**. Xem `design-first.md`.

## 3. Mô tả chức năng từ đề bài

1. Đăng ký, đăng nhập, quản lý tài khoản và thông tin cử tri.
2. Xác thực đa yếu tố kết hợp mật khẩu, thiết bị đã đăng ký và sinh trắc học (vân tay hoặc khuôn mặt).
3. Quản lý cuộc bầu chọn, danh sách ứng viên, thời gian và trạng thái bỏ phiếu.
4. Cấp quyền bỏ phiếu ẩn danh cho cử tri đủ điều kiện.
5. Thực hiện bỏ phiếu, mã hóa lá phiếu ngay trên thiết bị di động trước khi gửi đến máy chủ.
6. Xác nhận trạng thái tiếp nhận phiếu, ngăn chặn bỏ phiếu nhiều lần.
7. Kiểm phiếu, thống kê và công bố kết quả sau khi cuộc bầu chọn kết thúc.
8. Quản lý phiên đăng nhập, thiết bị đăng nhập và nhật ký hoạt động bảo mật.

## 4. Các cơ chế bảo mật dự kiến trong nội dung đăng ký

| Cơ chế | Nội dung dự kiến cần nghiên cứu và thiết kế |
| --- | --- |
| Xác thực đa yếu tố (MFA) | Kết hợp mật khẩu, khóa mật mã gắn với thiết bị và sinh trắc học thông qua Android BiometricPrompt. |
| Bảo mật lưu trữ | Dùng Android Keystore bảo vệ khóa; bảo vệ dữ liệu nhạy cảm và thông tin phiên lưu trên thiết bị. |
| Bảo mật truyền thông | HTTPS/TLS, xác minh chứng chỉ máy chủ; nghiên cứu Certificate Pinning nhằm hạn chế MITM và xem xét các đánh đổi vận hành. |
| Bảo mật lá phiếu | Dự kiến AES-256-GCM để mã hóa phiếu và RSA-OAEP để bảo vệ khóa AES; cần thiết kế tham số, ngữ cảnh, quản lý khóa và kiểm chứng. |
| Bảo vệ quyền riêng tư | Nghiên cứu Blind Signature để cấp quyền bỏ phiếu ẩn danh, hạn chế liên kết danh tính với phiếu. |
| Chống phát lại | Challenge–Response, nonce ngẫu nhiên, thời hạn và kiểm soát yêu cầu đã sử dụng. |
| Bảo mật phiên | Quản lý access token, refresh token, thời hạn và thu hồi phiên. |
| Kiểm soát truy cập | RBAC và xác minh quyền thực hiện chức năng tại máy chủ. |
| Bảo vệ mã và tính toàn vẹn ứng dụng | R8/ProGuard, hạn chế phân tích ngược và kiểm tra tính toàn vẹn theo phạm vi phù hợp. |
| Phát hiện môi trường không an toàn | Nghiên cứu phát hiện root, debugger, hooking và dấu hiệu can thiệp. |
| Bảo vệ ứng dụng/API | Kiểm tra đầu vào, giới hạn tần suất, chống brute force, injection và truy cập trái phép. |
| Kiểm thử bảo mật | Lựa chọn và đánh giá các kiểm soát phù hợp theo OWASP MASVS và MASTG. |

Codex phải giữ được mối liên hệ với các cơ chế đề xuất này. Nếu phương án nghiên cứu đề xuất thay đổi, thay thế hoặc giảm phạm vi một cơ chế, phải ghi rõ lý do và tác động tới mục tiêu đề tài; không âm thầm bỏ yêu cầu.

## 5. Các nhóm MASVS dự kiến xem xét

| Nhóm | Nội dung định hướng |
| --- | --- |
| MASVS-STORAGE | Bảo vệ dữ liệu lưu trên thiết bị, log và backup liên quan. |
| MASVS-CRYPTO | Dùng mật mã và quản lý khóa phù hợp. |
| MASVS-AUTH | Xác thực, sinh trắc học, phiên và phân quyền của ứng dụng. |
| MASVS-NETWORK | Giao tiếp mạng và xác minh máy chủ. |
| MASVS-PLATFORM | Tương tác an toàn với Android và các thành phần ứng dụng. |
| MASVS-CODE | Xử lý dữ liệu an toàn, chất lượng mã và quản lý thành phần phụ thuộc liên quan. |
| MASVS-RESILIENCE | Khả năng chống phân tích ngược và can thiệp. |
| MASVS-PRIVACY | Bảo vệ quyền riêng tư của cử tri. |

Đây là định hướng lựa chọn kiểm soát, không phải tuyên bố đã đáp ứng đầy đủ tám nhóm hoặc đạt chứng nhận. Codex phải chọn các yêu cầu áp dụng, đối chiếu tài liệu hiện hành và lập ma trận bằng chứng. Các yêu cầu của backend và giao thức bỏ phiếu cần được phân tích riêng bên cạnh kiểm thử ứng dụng Android.

## 6. Ý tưởng thực nghiệm từ đề bài

| Tình huống | Cơ chế dự kiến đánh giá |
| --- | --- |
| Đánh cắp dữ liệu lưu trên điện thoại | Chính sách lưu trữ, mã hóa và Android Keystore. |
| Nghe lén/can thiệp giao tiếp mạng | TLS, xác minh máy chủ; thử nghiệm pinning nếu được chọn. |
| Dịch ngược APK | R8/ProGuard và mức độ tăng khó khăn khi phân tích. |
| Can thiệp bằng Frida | Phát hiện hooking và kiểm tra tính toàn vẹn theo mô hình đe dọa. |
| Đánh cắp phiên đăng nhập | Quản lý token và thu hồi phiên. |
| Vượt màn hình xác thực sinh trắc học | Ràng buộc việc sử dụng khóa với xác thực; kiểm tra bằng chứng phía máy chủ. |
| Gửi lại yêu cầu | Thời hạn, nonce và cơ chế tiêu thụ yêu cầu một lần. |
| Thay đổi dữ liệu phiếu | Xác thực mật mã, ràng buộc ngữ cảnh và kiểm tra ở đúng thành phần có khả năng thực hiện. |
| Bỏ phiếu nhiều lần | Quyền dùng một lần, ràng buộc cơ sở dữ liệu và transaction. |
| Truy cập quản trị trái phép | RBAC và kiểm tra quyền phía máy chủ. |

Mỗi thực nghiệm phải có môi trường, điều kiện, bước tái hiện, kết quả kỳ vọng, kết quả quan sát và giới hạn. Phân biệt kiểm tra tự động, emulator và thiết bị thật. Không điền kết quả khi chưa chạy.

Nếu làm bản trước/sau, bản cơ sở phải được ghi là biến thể thực nghiệm có điểm yếu được lựa chọn. Mọi nghiệp vụ trong phương án sản phẩm đều được thiết kế cùng yêu cầu bảo mật ngay từ đầu.

## 7. Các lưu ý và câu hỏi nghiên cứu bắt buộc

Các mục dưới đây là vấn đề cần giải quyết trong hồ sơ thiết kế, chưa phải quyết định hoàn tất:

- Sinh trắc học trên thiết bị được liên kết với tài khoản/cử tri bằng quy trình nào? Ai xác nhận tư cách cử tri, đăng ký lần đầu, đổi thiết bị và khôi phục tài khoản?
- Làm sao ràng buộc xác thực sinh trắc học với thao tác dùng khóa và bằng chứng mà máy chủ kiểm tra được? Thiết bị thực nghiệm có hỗ trợ loại xác thực phù hợp không?
- Dữ liệu nào nằm ở miền danh tính/cấp quyền, dữ liệu nào nằm ở hòm phiếu? Cách kiểm soát header, token, log, tracing, IP và thời điểm có thể gây liên kết?
- Quyền ẩn danh được ràng buộc với cuộc bầu chọn và phiếu dự định gửi như thế nào? Giao thức và thư viện nào phù hợp?
- Cấp quyền một lần và sử dụng quyền một lần được đảm bảo ra sao khi có nhiều yêu cầu đồng thời?
- Mất phản hồi, gửi lại, mất credential hoặc mất máy được xử lý thế nào mà không phá vỡ tính duy nhất và phạm vi riêng tư?
- Các loại khóa nào cần tách biệt? Ai tạo, phân phối, giữ, thu hồi và hủy khóa? Ai có thể giải mã trước hoặc sau khi đóng cuộc bầu chọn?
- Bên nhận phiếu kiểm tra được gì ngay lúc tiếp nhận, và kiểm tra nào chỉ diễn ra khi kiểm phiếu? Biên nhận có ý nghĩa chính xác là gì?
- Phạm vi chống giả mạo, sửa đổi, xóa phiếu hoặc kiểm phiếu sai đến đâu? Những thuộc tính nào chưa được giải quyết?
- Certificate Pinning, root/hooking detection và làm rối mã có đánh đổi hoặc giới hạn nào cần ghi rõ?

Việc phát hiện root/Frida hoặc làm rối mã không được mô tả thành bảo đảm ngăn can thiệp tuyệt đối. Cần giải thích giới hạn của việc dùng sinh trắc học đã đăng ký trên một thiết bị đối với danh tính cử tri thực tế.

## 8. Phạm vi ban đầu để cân nhắc

Định hướng làm nguyên mẫu phục vụ môn học với dữ liệu giả lập. Có thể đề xuất mỗi cử tri chọn một ứng viên và giao diện quản trị đơn giản để dành công sức cho bảo mật. Các chi tiết này cần được ghi là giả định và điều chỉnh nếu giảng viên hoặc người dùng yêu cầu khác.

Android là nền tảng đã được xác định. Kotlin/Jetpack Compose, FastAPI và PostgreSQL từng được gợi ý trong trao đổi, nhưng chưa phải quyết định công nghệ đã chốt. Codex cần đánh giá mức phù hợp và các lựa chọn có ý nghĩa trước khi triển khai.

Chưa có yêu cầu triển khai cho bầu cử thực tế. Không tự mở rộng sang Java Card, blockchain, iOS hoặc các cơ chế mật mã nâng cao nếu không có lý do rõ ràng từ phạm vi nghiên cứu.

## 9. Điểm bắt đầu tra cứu

Danh sách sau chỉ là nguồn khởi đầu; chưa thay thế kết quả nghiên cứu. Khi sử dụng, Codex cần kiểm tra tài liệu hiện hành và ghi rõ nội dung nào hỗ trợ quyết định nào.

- [Android — Biometric authentication](https://developer.android.com/identity/sign-in/biometric-auth)
- [Android — Keystore](https://developer.android.com/privacy-and-security/keystore)
- [Android — Security with network protocols](https://developer.android.com/privacy-and-security/security-ssl)
- [Android — Network security configuration](https://developer.android.com/privacy-and-security/security-config)
- [OWASP MASVS](https://mas.owasp.org/MASVS/)
- [OWASP MASTG](https://mas.owasp.org/MASTG/)
- [RFC 9474 — RSA Blind Signatures](https://www.rfc-editor.org/rfc/rfc9474.html)
- [RFC 9700 — OAuth 2.0 Security Best Current Practice](https://www.rfc-editor.org/rfc/rfc9700.html)
- [NIST SP 800-38D — GCM/GMAC](https://csrc.nist.gov/pubs/sp/800/38/d/final)
