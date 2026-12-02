# Chỉ dẫn cho Codex

## Mục tiêu và bối cảnh

Đồ án môn An toàn bảo mật: xây dựng hệ thống bỏ phiếu điện tử trên Android với xác thực đa yếu tố, sinh trắc học và bảo vệ lá phiếu. Các yêu cầu bảo mật phải được tích hợp ngay trong phân tích nghiệp vụ, thiết kế, sơ đồ, triển khai và kiểm thử.

Đọc theo thứ tự:

1. `docs/project-brief.md`: đề bài và các cơ chế dự kiến.
2. `docs/design-first.md`: yêu cầu nghiên cứu, phân tích và thiết kế của môn học.
3. `TASKS.md`: giai đoạn hiện tại, tiến độ và quyết định còn mở.
4. Các tài liệu nghiên cứu/thiết kế đã được tạo và có liên quan đến nhiệm vụ.

## Giới hạn giai đoạn

Giai đoạn ban đầu chỉ nghiên cứu và thiết kế. Được đọc tài liệu, phân tích, viết đặc tả, giả mã, ví dụ thông điệp, hợp đồng API và nguồn sơ đồ. Chưa khởi tạo ứng dụng/backend, viết mã chức năng, tạo cơ sở dữ liệu vận hành hoặc triển khai hệ thống.

Nếu một giả định cần chương trình thử để xác minh, hãy đề xuất một PoC có mục tiêu và phạm vi rõ ràng. Không coi mô tả PoC là kết quả đã kiểm chứng.

Kết thúc giai đoạn bằng hồ sơ nghiên cứu và thiết kế để người dùng lựa chọn. Chỉ chuyển sang lập trình khi phương án đã được chốt và người dùng giao nhiệm vụ triển khai. Khi đó cập nhật trạng thái trong `TASKS.md`; quy tắc nghiên cứu trước khi quyết định và đồng bộ tài liệu vẫn áp dụng. Không yêu cầu xác nhận riêng cho từng thao tác đọc tài liệu, vẽ sơ đồ hoặc chi tiết trình bày thông thường.

## Nghiên cứu và thiết kế

- Bám yêu cầu trong project brief; tách yêu cầu đã chốt, cơ chế dự kiến và quyết định đang mở.
- Dùng tài liệu chính thức và nghiên cứu gốc khi phù hợp; ghi nguồn, phiên bản/ngày tham khảo, giới hạn và điều chưa xác minh.
- So sánh ít nhất hai phương án cho quyết định quan trọng khi thực tế có nhiều lựa chọn khả thi. Nêu lý do đề xuất, đánh đổi và lý do loại phương án khác.
- Phân tích tài sản, tác nhân, ranh giới tin cậy, khả năng kẻ tấn công, giả định và giới hạn phạm vi.
- Mỗi use case quan trọng phải có tiền/hậu điều kiện, quyền hạn, kiểm tra bảo mật, luồng thành công và các nhánh lỗi/từ chối/gửi lại.
- Liên kết yêu cầu, mối đe dọa, quyết định thiết kế, sơ đồ, kiểm soát và ca kiểm thử.
- Tài liệu và sơ đồ phải khớp nhau về bên giữ khóa, dữ liệu nhận được, cách xác thực, thời điểm kiểm tra và phạm vi ẩn danh.
- Không khẳng định đạt đầy đủ MASVS, ẩn danh tuyệt đối hoặc an toàn cho bầu cử thực tế khi chưa có căn cứ và kiểm chứng tương ứng.

## Khi đã chuyển sang lập trình

- Triển khai từng nghiệp vụ cùng các kiểm soát bảo mật và kiểm thử đã thiết kế.
- Dùng thư viện mật mã phù hợp; xác minh khả năng hỗ trợ, tham số và tính tương thích. Không tự tạo thuật toán mật mã.
- Giữ riêng các mục đích sử dụng khóa; không ghi mật khẩu, token, khóa riêng hoặc nội dung phiếu vào log.
- Giữ luồng gửi phiếu phù hợp với mục tiêu tách danh tính; kiểm tra cả header, cookie, logging và tracing.
- Kiểm thử tính nguyên tử, cạnh tranh và gửi lại của cơ chế cấp quyền/tiêu quyền.
- Cập nhật tài liệu, sơ đồ và tiêu chí nghiệm thu khi thay đổi thiết kế.
- Chỉ ghi test đạt khi đã chạy và có kết quả; phân biệt unit test, emulator và điện thoại thật.

## Cách báo cáo

Trình bày bằng tiếng Việt, giải thích thuật ngữ khi cần. Cuối mỗi nhiệm vụ nêu tài liệu hoặc tệp đã thay đổi, lý do, nguồn tham khảo, kết quả thực tế, các giả định còn mở và bước tiếp theo. Cập nhật `TASKS.md` đúng trạng thái; không đánh dấu nghiên cứu/kiểm thử hoàn thành chỉ vì đã tạo tệp.
