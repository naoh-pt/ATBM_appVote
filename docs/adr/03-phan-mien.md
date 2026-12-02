# ADR 03 · Đường đi của danh tính và phiếu

**Đề xuất, 01/12/2026.** UC06/07/10 phải tránh tạo khóa nối từ cử tri đến biên nhận. T06 gồm cả proxy, báo lỗi SDK và việc người vận hành tra backup.

| Cách bố trí | Ai có thể quan sát và công sức |
|---|---|
| Tách host, tiến trình, DB, tài khoản, kho log và backup | Issuer chỉ thấy người và B. Hòm chỉ thấy G cùng siêu dữ liệu kết nối trong lúc nhận. Dễ kiểm quyền theo miền. Công sức vừa vì phải duy trì hai cấu hình ingress và client. |
| Một API, hai schema trong một DB | Nhẹ cho nhóm nhỏ. Middleware, tài khoản chủ sở hữu và quan sát tập trung dễ nối hai sự kiện dù bảng phiếu không có userId. |
| Thêm trung gian che nguồn mạng | Có thể giảm khả năng hòm thấy IP cử tri. Tăng phụ thuộc về vận hành, độ trễ và giả định trung gian không thông đồng, vẫn còn tương quan thời điểm. |

Đề xuất phương án đầu. Hai miền chỉ chia sẻ siêu dữ liệu công khai của cuộc và tổng sau đóng. Hòm dùng origin riêng, không SDK định danh, không cookie jar, bearer, header theo dõi, ID thiết bị hoặc access log chi tiết. Bảng nhận và log không lưu IP/thời gian từng phiếu. Hạn mức tổng theo cuộc tại hòm, tránh lưu định danh dài hạn. Người kiểm phiếu chỉ nhận bản xuất ẩn danh đã niêm phong. Nếu dùng chung máy/nhà vận hành thì phải công khai giả định tin người quản trị đó.

K10, K14, K16 kiểm request thực qua hai ingress, cấu hình error log, quyền đọc kho và bản sao. Dùng dữ liệu mồi giả thay cho dữ liệu thật. [OWASP MASVS-PRIVACY](https://mas.owasp.org/MASVS/) · [Phạm vi chữ ký mù](https://www.rfc-editor.org/rfc/rfc9474.html#section-7)

M1 chọn hai origin HTTPS và hai tiến trình Go, với tài khoản chỉ đọc và quyền kết nối riêng cho từng DB. Cả hai DB nằm trong một cụm loopback và các tiến trình chạy dưới quyền của người dùng Windows phát triển. Mô hình demo vì thế yêu cầu tin người quản trị cục bộ. Hòm chỉ cho phép các header vận chuyển cần thiết và không ghi log từng yêu cầu. Android debug dùng CA cục bộ qua cấu hình mạng; bản release dùng CA hệ thống. [Cách chạy M1](../../README.md#chạy-m1-trên-windows)
