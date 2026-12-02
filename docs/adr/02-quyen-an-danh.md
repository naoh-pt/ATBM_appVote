# ADR 02 · Cấp quyền gắn với một phong bì

**Đề xuất, 01/12/2026.** UC05–07 cần ngăn cử tri dùng một suất cho hai phiếu và hạn chế miền cấp ghép người với phiếu. Xét T04/T05/T06.

| Lựa chọn | Luồng, bảo đảm và chi phí |
|---|---|
| Ký mù RFC 9474 trên quyền gắn H(E) | Máy tạo serial, mã hóa lựa chọn, làm mù và chỉ gửi B qua phiên. Máy chủ duyệt tư cách, ký B bằng khóa riêng của cuộc. Hòm xác minh chữ ký trên prepared và tự tính H(E). Công sức cao cho native, trạng thái bí mật và vector. |
| Token ngẫu nhiên do máy chủ cấp | Máy chủ sinh token cho cử tri, hòm kiểm chữ ký hoặc tra cứu. Dễ demo cấp một lần, nhưng token có thể nối trực tiếp bản ghi cấp với lần nộp. |
| Ký mù serial cho phép chọn phiếu sau cấp | Tách thời điểm cấp/nộp thuận lợi hơn cho riêng tư theo thời gian. Muốn chống thay phong bì bởi người cầm credential cần cơ chế chứng minh sở hữu khóa tạm thời hoặc ràng buộc bổ sung. |

Đề xuất phương án đầu. Đổi lại, lựa chọn cố định từ lúc xin ký, người mất kho chờ có thể mất quyền. Hòm tin issuer không tự cấp khống. Khóa ký riêng theo eid cùng M cố định chặn việc xin ký mù ở cuộc này rồi dùng khóa chung ở cuộc khác. Phải kiểm prefix của PrepareRandomize là thành phần của byte được ký. Cụm cử tri nhỏ, địa chỉ mạng và thời điểm còn có thể liên kết.

P2 và K05–K10 kiểm liên thông Rust/CIRCL, byte ký đúng, biến thể sai, cấp cạnh tranh và từ chối đổi phong bì. [RFC 9474](https://www.rfc-editor.org/rfc/rfc9474.html) · [CIRCL](https://pkg.go.dev/github.com/cloudflare/circl/blindsign/blindrsa) · [Thư viện Rust](https://docs.rs/blind-rsa-signatures/0.18.0/blind_rsa_signatures/)

Sau P2, ứng viên đưa sang tích hợp là `blind-rsa-signatures 0.19.0` với CIRCL `1.6.5`. Trình thử Android x86_64 đã khôi phục được yêu cầu giữa hai tiến trình qua các kiểu công khai của thư viện. JNI, Keystore và vòng đời ứng dụng vẫn cần thử khi tích hợp. [Biên bản PoC](../poc-results.md)
