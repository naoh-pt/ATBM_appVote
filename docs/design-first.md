# Yêu cầu nghiên cứu và thiết kế bảo mật trước khi lập trình

## 1. Yêu cầu trọng tâm của môn học

Các nghiệp vụ bảo mật phải được tích hợp từ quá trình phân tích và thiết kế, thể hiện rõ trong báo cáo và các sơ đồ. Mỗi chức năng khi triển khai phải đi cùng các kiểm soát và kiểm thử đã thiết kế cho nó.

Giai đoạn đầu chỉ tạo hồ sơ nghiên cứu, đặc tả, phương án, mô hình và sơ đồ. Chưa viết mã chức năng. Khi cần giả mã, cấu trúc thông điệp hoặc ví dụ API để diễn giải thiết kế, ghi rõ đây là đặc tả dự kiến.

Đầu ra phải cho phép người dùng hiểu phương án, so sánh lựa chọn và chốt hướng triển khai. Sau đó mới chuyển sang nhiệm vụ lập trình.

## 2. Nghiên cứu có nguồn và có so sánh

Nghiên cứu các hướng giải quyết liên quan trước khi đề xuất kiến trúc. Ưu tiên nguồn chính thức của Android, OWASP, tài liệu giao thức, nghiên cứu gốc và tài liệu thư viện.

Với mỗi quyết định quan trọng có nhiều phương án khả thi, so sánh ít nhất hai phương án. Chỉ so sánh những khác biệt có ý nghĩa với yêu cầu, không tạo danh sách công nghệ hình thức.

Một mục so sánh cần có:

- Vấn đề và yêu cầu cần giải quyết.
- Luồng hoạt động, thành phần và dữ liệu liên quan.
- Các bảo đảm, giới hạn và giả định tin cậy.
- Khả năng tích hợp Android/backend.
- Mức phức tạp, công sức và khả năng kiểm thử.
- Thư viện dự kiến, mức độ hỗ trợ và điều chưa xác minh.
- Nguồn, phiên bản hoặc ngày tham khảo.
- Phương án đề xuất, lý do lựa chọn, đánh đổi và lý do không chọn phương án khác.

Các yêu cầu từ người dùng và các gợi ý kỹ thuật phải được phân biệt. Khi có nhiều cách hiểu, Codex ghi giả định rõ ràng và nêu những lựa chọn quan trọng cần chốt ở cuối hồ sơ; vẫn tiếp tục các phần nghiên cứu độc lập có thể thực hiện.

## 3. Đặc tả nghiệp vụ có bảo mật

Mỗi use case quan trọng phải mô tả:

- Mục tiêu, tác nhân, quyền hạn, tiền điều kiện và hậu điều kiện.
- Tài sản/dữ liệu cần bảo vệ.
- Luồng thành công và kiểm tra bảo mật theo từng bước.
- Luồng thất bại, bị từ chối, hết hạn, thu hồi và gửi lại.
- Trách nhiệm trên Android và trách nhiệm trên máy chủ.
- Tiêu chí nghiệm thu và yêu cầu bảo mật liên quan.

Các nghiệp vụ cần xem xét gồm đăng ký/quản lý tài khoản, liên kết/thu hồi thiết bị, xác thực và phiên, xác minh tư cách cử tri, cấp quyền ẩn danh, gửi phiếu một lần, xử lý mất phản hồi, quản lý cuộc bầu chọn, quản lý khóa, kiểm phiếu và nhật ký bảo mật.

Ví dụ: đặc tả gửi phiếu phải chứa các điều kiện của cuộc bầu chọn, kiểm tra quyền, phạm vi của quyền, cách lưu phiếu cùng trạng thái tiêu quyền, ý nghĩa biên nhận và hành vi khi gửi lại. Màn hình và thông báo phải phản ánh đúng các trạng thái đó.

## 4. Mô hình đe dọa

Xác định tài sản, tác nhân hợp lệ, đối tượng tấn công, khả năng tấn công giả định, ranh giới tin cậy, điểm kiểm tra và các bên phải tin cậy.

Xem xét ứng dụng Android, hệ điều hành/thiết bị, mạng, API, cơ sở dữ liệu, dịch vụ cấp quyền, hòm phiếu, thành phần kiểm phiếu và dữ liệu vận hành/log. Có thể dùng phương pháp mô hình đe dọa phù hợp; giải thích lý do chọn và áp dụng nhất quán.

Ghi rõ các giả định quan trọng về thiết bị, người giữ khóa, thông đồng giữa các bên, tư cách cử tri và phạm vi triển khai. Các nguy cơ nằm ngoài phạm vi vẫn cần được nêu và giải thích ảnh hưởng đến tuyên bố bảo mật.

## 5. Bộ sơ đồ cần thiết

Chọn bộ sơ đồ vừa đủ cho các luồng rủi ro cao, tránh lặp thông tin. Dùng dạng nguồn có thể sửa và bản render để đưa vào báo cáo. Kiểm tra khả năng đọc, nhãn và tính nhất quán của sơ đồ trước khi coi là hoàn thành.

| Sơ đồ | Nội dung phải thể hiện |
| --- | --- |
| Use case | Tác nhân, vai trò, quyền hạn và nghiệp vụ xác thực/cấp quyền/thu hồi/bỏ phiếu/kiểm phiếu; có thể bổ sung misuse case cho hành vi lạm dụng chính. |
| Kiến trúc và luồng dữ liệu | Ranh giới tin cậy, miền danh tính/cấp quyền/hòm phiếu/kiểm phiếu, dữ liệu qua ranh giới, nơi giữ khóa và nơi kiểm tra. |
| Activity | Các quyết định cho phép/từ chối, xác thực thất bại, không đủ điều kiện, hết hạn, đã dùng quyền, cuộc bầu chọn đã đóng và mất kết nối. |
| Sequence | Thứ tự gọi, nội dung thông điệp, bằng chứng xác thực, bên kiểm tra chữ ký/quyền, giao dịch dữ liệu và các nhánh lỗi/retry. |
| State machine | Trạng thái và điều kiện chuyển của cuộc bầu chọn, quyền hoặc phiên; chặn các chuyển trạng thái trái phép. |
| ERD/mô hình dữ liệu | Tách dữ liệu danh tính và phiếu, ràng buộc duy nhất, trạng thái, hạn dùng, thu hồi và dữ liệu phục vụ xử lý gửi lại. |

Các sequence ưu tiên:

1. Liên kết thiết bị và xác thực challenge–response.
2. Xác minh điều kiện và cấp quyền ẩn danh.
3. Gửi phiếu, tiêu quyền một lần, xử lý trùng và mất phản hồi.
4. Đóng cuộc bầu chọn và kiểm phiếu.

Mỗi sơ đồ có diễn giải mục tiêu nghiệp vụ, kiểm soát bảo mật, điều kiện thất bại và giới hạn. Các sơ đồ phải khớp phương án, API, dữ liệu và quyền giữ khóa.

Các kiểm tra nhất quán quan trọng:

- Luồng gửi phiếu có vô tình chứa danh tính từ token, cookie, mã thiết bị hoặc chữ ký dài hạn không?
- Có ghi dữ liệu định danh vào log/tracing ở hòm phiếu hoặc tạo đường liên kết qua dữ liệu vận hành không?
- Bên nào thực sự có khả năng kiểm tra chữ ký, giải mã, xác thực tag hoặc xác định nội dung phiếu?
- Trạng thái tiêu quyền và ghi phiếu có cùng ranh giới giao dịch không?
- Gửi lại sau mất phản hồi có tạo thêm quyền/phiếu không?
- Thu hồi thiết bị/phiên ảnh hưởng đến những quyền ẩn danh đã phát như thế nào?
- Sơ đồ có mô tả đúng điều kiện đóng cuộc và giả định về người giữ khóa không?

## 6. Quyết định thiết kế (ADR)

Tạo ADR cho những lựa chọn ảnh hưởng lớn, ví dụ MFA/liên kết thiết bị, cấp quyền ẩn danh, phân tách dữ liệu, quản lý khóa và kiểm phiếu, chống dùng lại/retry.

Mỗi ADR gồm bối cảnh, yêu cầu, đe dọa, các phương án, bảng so sánh, nguồn, phương án đề xuất/đã chọn, đánh đổi, giả định, giới hạn và cách kiểm chứng. Ghi rõ trạng thái như `Đề xuất` hoặc `Đã chọn`; không tự ghi đã được người dùng chấp thuận.

## 7. Ma trận truy vết và kế hoạch kiểm thử

Lập ma trận theo chuỗi:

**Yêu cầu nghiệp vụ → mối đe dọa → yêu cầu bảo mật → ADR/phương án → sơ đồ → thành phần thực hiện → ca kiểm thử → bằng chứng.**

Gắn MASVS/MASTG khi phù hợp. Yêu cầu đặc thù của bỏ phiếu, API và tính nhất quán cơ sở dữ liệu cần có cách đánh giá riêng.

Mỗi ca kiểm thử gồm mục tiêu, môi trường, tiền điều kiện, dữ liệu, bước thực hiện, kết quả kỳ vọng, bằng chứng cần thu và giới hạn. Có cả ca thành công, ca từ chối, cạnh tranh và sự cố mạng khi cần.

Ở giai đoạn thiết kế, ghi `Dự kiến` hoặc `Chưa kiểm thử`. Không biến kết quả kỳ vọng thành kết quả quan sát. Khi thực nghiệm sau này phải ghi môi trường, phiên bản và kết quả thực tế.

## 8. Tài liệu đầu ra

- `docs/research.md`: nghiên cứu liên quan và so sánh phương án.
- `docs/requirements.md`: đặc tả nghiệp vụ và yêu cầu bảo mật có mã định danh.
- `docs/design.md`: kiến trúc, mô hình đe dọa, diễn giải sơ đồ và liên kết các tài liệu chi tiết.
- `docs/crypto-protocol.md`: giao thức, cấu trúc thông điệp, vòng đời khóa, lỗi và retry.
- `docs/diagrams/`: nguồn sơ đồ và bản render.
- `docs/adr/`: bản ghi quyết định quan trọng.
- `docs/security-tests.md`: ma trận truy vết và kế hoạch kiểm thử.
- `TASKS.md`: trạng thái và kế hoạch triển khai sau khi chọn phương án.

Không cần tạo tệp trống cho đủ danh mục. Tài liệu được tạo cùng nội dung thực chất. Có thể điều chỉnh cách tổ chức nếu làm rõ hơn, nhưng giữ liên kết và khả năng tìm đọc.

## 9. Yêu cầu trình bày báo cáo

Hồ sơ và báo cáo phải giải thích được đã nghiên cứu gì, lựa chọn vì sao, bảo mật nằm ở bước nghiệp vụ nào, sơ đồ nào thể hiện, giả định nào còn tồn tại và kiểm chứng bằng cách nào.

Cấu trúc nội dung đề xuất:

1. Bài toán, phạm vi, tác nhân và yêu cầu môn học.
2. Nghiên cứu liên quan, phương án và lý do lựa chọn.
3. Phân tích nghiệp vụ, yêu cầu bảo mật và mô hình đe dọa.
4. Thiết kế, sơ đồ, giao thức, dữ liệu và quản lý khóa.
5. Triển khai theo thiết kế (chỉ viết khi đã thực hiện).
6. Thực nghiệm, bằng chứng và đánh giá (chỉ kết luận từ kết quả có thật).
7. Giới hạn và hướng phát triển.

Bảo mật phải xuất hiện xuyên suốt các phần phân tích và thiết kế, đồng thời có thể có mục tổng hợp riêng để tiện đối chiếu.

## 10. Điều kiện chuyển sang triển khai

Hồ sơ cần làm rõ phạm vi, bảo đảm, giả định, mô hình đe dọa, lựa chọn quan trọng, tính nhất quán của thiết kế và tiêu chí nghiệm thu. Các điểm chưa giải quyết phải được liệt kê và đánh giá ảnh hưởng.

Kết thúc nhiệm vụ nghiên cứu bằng đề xuất có thể xem xét và các lựa chọn cần chốt. Chưa tự chuyển sang lập trình sản phẩm trong cùng nhiệm vụ nghiên cứu. Khi người dùng đã chốt phương án và giao triển khai, cập nhật giai đoạn, rồi thực hiện từng nghiệp vụ cùng kiểm soát và kiểm thử của nó.
