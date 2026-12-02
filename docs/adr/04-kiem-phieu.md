# ADR 04 · Quyền mở phong bì và kiểm phiếu

**Đề xuất, 01/12/2026.** UC04/08/09 cần giữ bí mật trong lúc nhận, phát hiện sửa phiếu và giới hạn khả năng đọc sớm (T03/T05/T08).

| Lựa chọn | Khả năng và đánh đổi |
|---|---|
| AES-GCM mỗi phiếu, bọc khóa bằng RSA-OAEP, người kiểm giữ khóa ngoại tuyến | Điện thoại chỉ có khóa công khai. Hòm kiểm quyền gắn bản mã; mở khóa và kiểm tag tập trung sau đóng. Chi phí vừa, cần niêm phong khóa, sao dự phòng và tin người kiểm. |
| Giữ khóa giải mã tại backend trực tuyến | Dễ kiểm phiếu hợp lệ sớm, ít bước bàn giao. Tăng khả năng đọc phiếu trước hạn, đặc biệt nếu chung quyền quản trị với issuer. |
| Giải mã theo ngưỡng và bằng chứng kiểm toán công khai | Giảm sự phụ thuộc một người giữ khóa. Thiết kế phải thay mô hình khóa, nghi thức và cách kiểm kết quả. Công sức cao, cần chuyên môn và nhiều người tham gia. |

Đề xuất phương án ngoại tuyến với người giữ khóa khác quản trị hòm. Nộp thành công chỉ xác nhận phong bì đã lưu. Nếu người giữ khóa nhận được bản mã trước hạn, họ có khả năng giải mã sớm. Hai bản biên bản đối soát hạn chế sửa đổi sau bàn giao. Xóa phiếu trước chốt, kiểm sai có chủ đích và cưỡng ép cử tri vẫn là giới hạn.

P3 và K07/K11/K12/K17 kiểm sai ngữ cảnh, khóa sai, tag sai, đóng cuộc và đối soát. [SP 800-38D](https://nvlpubs.nist.gov/nistpubs/Legacy/SP/nistspecialpublication800-38d.pdf) · [RFC 8017](https://www.rfc-editor.org/rfc/rfc8017.html) · [Helios, USENIX 2008](https://www.usenix.org/legacy/events/sec08/tech/full_papers/adida/adida.pdf)
