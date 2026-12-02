# ADR 01 · Liên kết cử tri, thiết bị và phiên

**Đề xuất, 01/12/2026.** UC01–03 và UC06 cần phân biệt người được ghi danh, người mở khóa máy và bằng chứng mà máy chủ thực sự nhận. T01/T02 là rủi ro chiếm tài khoản hoặc dùng lại phiên.

| Lựa chọn | Bằng chứng, giả định và chi phí |
|---|---|
| Duyệt trực tiếp + khóa ký auth-per-use | Cán bộ xác nhận cử tri giả lập, gửi mã một lần. Keystore ký nonce có mục đích, máy chủ so khóa đã đăng ký. Công sức vừa, cần tin quy trình đăng ký và môi trường Android. |
| Thêm Android Key Attestation | Máy chủ còn kiểm chuỗi chứng thực, challenge và điều kiện sử dụng khóa trong phần tương ứng được phần cứng thực thi. Công sức cao hơn cho chính sách trust root, trạng thái thu hồi và các mẫu máy. Vẫn cần cán bộ xác minh cử tri. |
| Phiên opaque / JWT | Opaque tra trạng thái mỗi lần gọi, đơn giản khi cần thu hồi tức thì. JWT xác minh tại nhiều nơi thuận tiện cho dịch vụ phân tán nhưng cần bổ sung tra trạng thái nếu phải chặn tức thì. |

Đề xuất cách thứ nhất cùng phiên opaque, một máy hoạt động và họ refresh xoay vòng. Lần đổi máy/mất mật khẩu cần tái kiểm qua danh sách gốc. Cán bộ ghi lý do, vô hiệu các phiên cũ trước cấp lại. Người khác đã thêm sinh trắc trên cùng máy có thể dùng khóa theo chính sách OS. Nếu cần tuyên bố server xác minh phần cứng, phải chọn phương án có attestation và thử trên máy thật.

Kiểm chứng bằng P1, K01–K04, K16. [Hướng dẫn BiometricPrompt](https://developer.android.com/identity/sign-in/biometric-auth) · [Attestation](https://developer.android.com/privacy-and-security/security-key-attestation) · [RFC 9700 §4.14](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.14)
