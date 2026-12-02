# ADR 05 · Một suất cấp, một lần tiếp nhận và retry

**Đề xuất, 01/12/2026.** UC06–08 phải xử lý T04/T07 khi hai yêu cầu tới đồng thời, đóng cuộc trong lúc ghi hoặc máy khách mất phản hồi.

| Lựa chọn | Tính nhất quán và chi phí |
|---|---|
| Giao dịch đồng bộ tại từng miền | Issuer khóa tư cách, unique theo tài khoản/cuộc và lưu đáp ứng mù. Hòm khóa hàng cuộc, một hàng chứa toàn bộ dấu tiêu, phong bì, băm gói và biên nhận. Không cần giao dịch phân tán. Công sức vừa, giới hạn thông lượng từng cuộc. |
| Hàng đợi và worker | Đỡ tải đột biến nhưng phải có idempotency ở cả lúc ghi hàng đợi lẫn lúc commit phiếu, phục hồi worker và cơ chế trạng thái chờ. Chi phí cao cho nguyên mẫu. |
| Tách đánh dấu đã dùng và ghi phiếu thành hai lần commit | Dễ lập trình đường đi thành công nhưng có thể mất quyền mà chưa có phiếu hoặc ngược lại. Không đạt yêu cầu khi có sự cố. |

Đề xuất cách đầu. Thiết bị ghi bền yêu cầu trước khi gửi. Issuer trả lại phản hồi đúng B trong cửa sổ cấp. Hòm trả lại biên nhận cho đúng G đã nhận trong hạn lưu, kể cả sau đóng. Chỉ xác nhận sau commit. Mọi giao dịch nhả khóa khi rollback. Nếu mất toàn bộ kho chờ, khôi phục hồ sơ danh tính không làm hồi sinh bí mật bỏ mù hay cấp thêm một suất.

P4 và K05/K08/K09/K11 kiểm hai kết nối thực, ghi rollback, response thất lạc và cạnh tranh với lệnh đóng. [Khóa hàng PostgreSQL](https://www.postgresql.org/docs/current/explicit-locking.html) · [Ràng buộc duy nhất](https://www.postgresql.org/docs/current/ddl-constraints.html)
