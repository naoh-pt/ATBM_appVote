# Hồ sơ thiết kế hệ thống bỏ phiếu Android

**Bản đề xuất để xem xét · 01/12/2026.** Cử tri xác thực ở miền danh tính để nhận đúng một quyền bỏ phiếu. Android gửi quyền và phong bì mã hóa qua một kết nối riêng sang hòm. Một người giữ khóa độc lập mở phong bì sau khi cuộc đã đóng. Hồ sơ hướng đến nguyên mẫu môn học với danh sách cử tri giả lập.

## Đọc và thẩm định hồ sơ

| Câu hỏi | Tài liệu |
|---|---|
| Đề bài bắt buộc gì, ai có quyền làm gì, thế nào là thành công? | [Phạm vi, 10 use case và 12 điều kiện an toàn](requirements.md) |
| Đã nghiên cứu gì, còn phụ thuộc thư viện và thiết bị nào? | [So sánh phương án, nguồn gốc và bốn PoC đề nghị](research.md) |
| Đang đề xuất các quyết định nào? | [Danh tính và phiên](adr/01-danh-tinh.md) · [Quyền ẩn danh](adr/02-quyen-an-danh.md) · [Tách miền](adr/03-phan-mien.md) · [Kiểm phiếu](adr/04-kiem-phieu.md) · [Giao dịch](adr/05-giao-dich.md) |
| Những byte nào đi qua mạng, bên nào có thể kiểm chứng? | [Thông điệp, giao dịch, vòng đời khóa và lỗi](crypto-protocol.md) |
| Nghiệm thu từng thuộc tính bằng gì? | [Ma trận truy vết và kế hoạch kiểm thử](security-tests.md) · [Tiến độ](../TASKS.md) |

## Kiến trúc và ranh giới tin cậy

![Luồng dữ liệu và bên giữ khóa](diagrams/D2.png)

- **Thiết bị.** Ứng dụng thấy danh tính và lựa chọn, Android/Keystore cưỡng chế điều kiện sử dụng khóa thiết bị. Ứng dụng kiểm M công khai, xin xác nhận trước khi khóa lựa chọn, giữ bí mật làm mù và chuyển sang client HTTP độc lập khi nộp. Tin thiết bị hiển thị và mã hóa đúng ý định. Thiết bị bị kiểm soát có thể đọc hoặc thay lựa chọn trước khi mã hóa.
- **Danh tính và cấp quyền.** Hai chức năng thuộc cùng miền tin cậy trong nguyên mẫu. Cán bộ ghi danh và duyệt tư cách. Dịch vụ tra phiên và danh sách, kiểm chữ ký thiết bị, ký B và ghi một suất đã dùng. Miền này biết người đã xin cấp. Bản sao của DB cấp không chứa serial rõ, H(E), G hoặc receipt.
- **Hòm phiếu.** Host nộp ẩn danh có TLS và kho riêng. Tách listener quản trị có MFA khỏi listener nộp. Cổng quản trị nhận lệnh từ vai trò quản trị đã xác minh, kiểm quyền theo eid, với thông tin xác thực dịch vụ giới hạn cho tác vụ điều khiển. Không chuyển tiếp token danh tính tới đường nộp. Chỉ chấp nhận body đã đặc tả, header vận chuyển cần thiết và kiểu nội dung cố định. Từ chối header định danh hoặc tracking do client gửi, loại header chuyển tiếp ở proxy trước khi ra upstream. Proxy không ghi body/headers/IP/URL chứa bí mật. Lỗi không đẩy dump vào hệ thống tracing.
- **Kiểm phiếu.** Máy ngoại tuyến có khóa riêng OAEP, bản chụp G và M đã đối chiếu. Người kiểm đọc riêng từng lựa chọn trong quá trình đếm, vì thế phải tin người này giữ bí mật. Người kiểm không nhận danh sách cử tri, session hay B. Quản trị chỉ nhận biên bản và thống kê. Kiểm toán viên đọc sự kiện tối thiểu được phân công.
- **Hạ tầng.** Hệ điều hành, TLS termination, DB, bản sao lưu và quản trị hạ tầng là các ranh giới riêng. Tại thời điểm nhận, đầu TLS vẫn thấy IP và thời điểm. Tách tài khoản hệ điều hành, DB role, backup và người có quyền truy cập. Nếu chỉ có một máy chạy demo thì ghi rõ người quản trị máy có thể quan sát cả hai miền. Tín hiệu integrity thiết bị, nếu được chọn, chỉ đi vào miền danh tính.

## Mô hình đe dọa

Phân tích theo luồng dữ liệu và điểm kiểm quyền: ở mỗi ranh giới xét giả danh, sửa/xóa, lộ dữ liệu, chối bỏ, gián đoạn và vượt quyền (STRIDE), rồi xét thêm khả năng nối danh tính và thời điểm. Mức ưu tiên phản ánh hậu quả với cuộc giả lập. T01–T08 ưu tiên trước khi chấp nhận một phiếu, T09–T10 còn ảnh hưởng khả năng vận hành và an toàn trên thiết bị.

| Mã | Tác nhân có khả năng gì, tài sản nào bị ảnh hưởng | Điểm chặn trong nghiệp vụ | Nguy cơ còn lại |
|---|---|---|---|
| T01 | Người biết mật khẩu hoặc có máy thất lạc xin đăng ký máy mới, cán bộ gán nhầm hồ sơ. | UC01–03, đối chiếu trực tiếp, mã một lần, chứng minh khóa, thu hồi máy cũ và mọi phiên. | Cán bộ gian lận, nhiều người cùng đăng ký sinh trắc, quy trình xác minh thực tế yếu. |
| T02 | Người có token/chữ ký cũ gọi lại thao tác khác hoặc duy trì phiên đã thu hồi. | UC03/06 kiểm audience, mục đích, context, hạn, nonce, khóa và trạng thái máy/phiên. | Access bị lấy có thể dùng trong phạm vi phiên trước khi bị thu hồi. Cấp quyền mới cần thêm bằng chứng ký. |
| T03 | Quản trị sai quyền hoặc bên phân phối thay ứng viên, giờ, khóa kiểm phiếu; kẻ nghe mạng đổi endpoint. | UC04/08 đóng băng M, TLS, đối chiếu dấu vân tay, RBAC theo cuộc và giờ máy chủ. | Tin quản trị M và PKI. Phân phối cấu hình khác từng cử tri tạo kênh đánh dấu. |
| T04 | Cử tri gửi song song hai B, xin cấp sai tư cách hoặc dùng chữ ký từ cuộc khác. | UC05/06 khóa hàng tư cách, UNIQUE, ký bằng khóa riêng theo cuộc, kiểm m và eid ở hòm. | Issuer giữ khóa có thể cấp khống. Số tổng cuối chỉ phát hiện một số bất nhất. |
| T05 | Người giữ gói đổi ciphertext sau cấp, tráo keyId hoặc cố tình mã hóa phiếu không hợp lệ ngay từ đầu. | UC06/07 xác minh phạm vi và H(E), UC09 kiểm GCM tag, kiểu và danh sách. | Một cử tri có quyền có thể làm hỏng chính phiếu của mình; hòm không thể phát hiện hết khi nhận. |
| T06 | Người vận hành đối chiếu cookie, header, log/trace, thời điểm, IP hoặc snapshot DB với sổ cấp. | UC06/07/10 tách client, host, DB, log, sao lưu và quyền đọc, số liệu tổng hợp. | Nhà mạng/người vận hành thông đồng, cỡ nhóm nhỏ, thứ tự ghi vật lý và lưu lượng vẫn hỗ trợ tương quan. |
| T07 | Hai request cùng serial, crash giữa ghi và trả, đóng cuộc khi đang nhận, khôi phục DB từ bản cũ. | UC06–08 khóa hàng và unique, ghi một hàng, chỉ trả sau commit, chụp sổ đã đóng. | Rollback cả DB về bản cũ có thể hồi sinh quyền. Khi sự cố backup phải ngừng nhận, đối soát hai sổ, tránh tiếp tục một cuộc với sổ không chắc chắn. |
| T08 | Hòm xóa phiếu, người kiểm mở sớm, thay bản chụp hoặc công bố tổng sai. | UC08/09 giữ khóa ngoại tuyến, niêm phong bản chụp, đối soát số nhận và băm, tái kiểm độc lập theo biên bản. | Không có bằng chứng công khai đầy đủ, không phát hiện chắc chắn bỏ sót trước chốt, không ngăn người giữ khóa gian lận. |
| T09 | Client gửi dữ liệu sai kiểu, quá lớn, vượt quyền quản trị hoặc gây cạn tài nguyên ký mù. | UC01/04/06/07 kiểm schema, whitelist, truy vấn tham số hóa, hạn mức trước thao tác mật mã, RBAC và giới hạn concurrency. | DoS quy mô lớn hoặc mất dịch vụ có thể ngăn cử tri nộp trước hạn. |
| T10 | Người có quyền đọc file/backup máy, ứng dụng khác hoặc môi trường bị can thiệp trích credential, sửa UI, thu log. | UC02/03/06/07/10 lưu riêng có mã hóa, loại khỏi backup, giảm dữ liệu, cấu hình export tối thiểu, R8 và cảnh báo bất thường. | Root hoặc code chạy trong process có thể dùng dữ liệu lúc mở. Phát hiện root/hooking chỉ là tín hiệu. |

Không mô hình hóa bầu cử bắt buộc theo luật, thiết bị đầu cuối hoàn toàn thù địch, chống mua phiếu/ép buộc, ẩn lưu lượng toàn mạng hoặc kiểm chứng đầu cuối cho công chúng. Người cầm trọn G có thể gửi nó trước cử tri. Biên nhận và dữ liệu cử tri tự tiết lộ vẫn có thể được dùng trong cưỡng ép. Nguyên mẫu cần người ghi danh trung thực, issuer bảo vệ khóa, đồng hồ tin cậy, DB bền và người giữ khóa tuân thủ niêm phong.

## Dữ liệu, lưu giữ và sự cố

| Kho và quyền đọc/ghi | Nội dung, ràng buộc, thời gian đề xuất |
|---|---|
| Thiết bị, vùng riêng | Access trong RAM. Refresh và bản chờ cấp/nộp mã hóa bằng hai khóa khác nhau. Sau xác nhận giữ receipt nếu người dùng cần, xóa G và dữ liệu bí mật. Khi chưa rõ kết quả giữ G để retry. Không sao lưu, tự điền, sao chép hoặc đưa dữ liệu nhạy cảm vào notification/crash report. Hết hạn đối soát thì xóa phần còn lại. |
| DB danh tính, cán bộ ghi danh / dịch vụ cấp | Account có mã cử tri unique, mật khẩu băm; Device FK tài khoản, tối đa một máy hoạt động; Session và lịch sử xoay refresh; Challenge một lần theo mục đích; Eligibility khóa chính (account,eid); Issue cùng khóa chính và FK đến Eligibility. Không xóa suất khi thu hồi máy. Lưu phiên tới hết cửa sổ phát hiện tái dùng. |
| Thông tin công khai | ElectionConfig giữ M và m, phiên bản, ứng viên, start/end và trạng thái cho phép. DRAFT → READY khi hai miền đã đối chiếu. Chuyển OPEN theo lịch khi đã READY. Từ end tự chặn cấp/nộp mới ở cả hai miền, ngay cả khi quản trị chưa đóng. |
| DB hòm, chỉ tiến trình nhận và người vận hành được phân quyền | Election khóa theo eid; Ballot(eid, H(serial), G, H(G), receipt). UNIQUE theo eid và băm serial. Hàng bắt buộc đủ mọi giá trị. Không lưu IP, giờ nhận từng phiếu, danh tính, mã thiết bị hoặc FK về sổ cấp. Bản sao vật lý, WAL và tài khoản đặc quyền vẫn nằm trong mô hình tin cậy. |
| Kiểm phiếu và kiểm toán | Bản chụp đã đóng, số hàng và băm, biên bản ký giấy, kết quả từng ứng viên và số lỗi. Danh tính chỉ ghi loại sự kiện, người vận hành/hồ sơ khi cần và kết quả, không ghi bí mật hoặc nội dung phiếu. Hòm chỉ ghi tổng và sự kiện quản trị, không log G/serial/receipt. |
| Kết thúc demo | Đề xuất giữ sổ cấp, bản chụp, gói đã nhận và biên bản đến 7 ngày sau công bố để retry/đối soát, sau đó hủy dữ liệu chi tiết và khóa kể cả backup theo lịch xóa. Khi cuộc bị đình chỉ, người phụ trách phải quyết định thời hạn niêm phong. Chỉ giữ thống kê đã duyệt cho báo cáo. Thời hạn chờ nhóm chốt. |

## Bộ sơ đồ để đưa vào báo cáo

Mỗi hình có nguồn SVG sửa được bằng trình biên tập vector hoặc văn bản và bản PNG để chèn vào báo cáo. Các hình sequence đọc các dòng từ trên xuống, đầu mũi tên chỉ bên nhận.

| Hình | Cách đọc, nhánh lỗi và giới hạn |
|---|---|
| D1 [Use case](diagrams/D1.png) · [SVG](diagrams/D1.svg) | Phân nhiệm đăng ký, quản trị, kiểm phiếu và kiểm toán. Người sai vai trò bị từ chối tại API. Cùng cử tri dùng hai kênh khác nhau ở UC06 và UC07. |
| D2 [Kiến trúc/DFD](diagrams/D2.png) · [SVG](diagrams/D2.svg) | Mũi tên Android–hòm chỉ mang G và biên nhận. Hòm từ chối request mang định danh. Tách miền không xóa khả năng liên kết qua siêu dữ liệu mạng. |
| D3 [Activity](diagrams/D3.png) · [SVG](diagrams/D3.svg) | Theo đường dọc tới commit. Nhánh phải phân biệt từ chối, đã nhận và chưa rõ. Quyết định đã tiêu serial đặt trước kiểm giờ cho lần nhận mới. |
| D4 [Sequence liên kết/MFA](diagrams/D4.png) · [SVG](diagrams/D4.svg) | Tiêu mã và challenge cùng thay đổi trạng thái. Không có chữ ký hợp lệ thì không mở phiên. Máy chủ tin cấu hình khóa ở phương án cơ sở. |
| D5 [Sequence cấp quyền](diagrams/D5.png) · [SVG](diagrams/D5.svg) | Chỉ gửi B sau ghi bền bí mật. B khác bị từ chối sau cấp. Máy chủ không thấy H(E) bên trong thông điệp mù. |
| D6 [Sequence tiếp nhận](diagrams/D6.png) · [SVG](diagrams/D6.svg) | Từ chối băm/chữ ký sai trước khi tiêu quyền. Một lần commit và retry G cho cùng receipt. Hòm chưa mở phiếu. |
| D7 [Sequence đóng và kiểm](diagrams/D7.png) · [SVG](diagrams/D7.svg) | Khóa hàng chặn đua với lần ghi cuối. Sai sổ dừng công bố, sai nội dung từng phiếu được đếm riêng. Bàn giao cần người giữ khóa trung thực. |
| D8 [State machine](diagrams/D8.png) · [SVG](diagrams/D8.svg) | Chỉ các cung vẽ mới được phép. Không sửa M sau READY. Cần bản chụp và biên bản đúng để công bố. Sự cố giữ nguyên trạng thái và khóa xử lý, không tái mở cuộc. |
| D9 [ERD logic](diagrams/D9.png) · [SVG](diagrams/D9.svg) | Chỉ có quan hệ theo cử tri trong DB danh tính. Hòm dùng khóa duy nhất theo serial/cuộc. Snapshot lấy tập G sau đóng. Sơ đồ bỏ qua chỉ mục vận hành và dữ liệu vật lý của DB. |

## Phương án vận hành cho tuần 1

Môi trường thử đã chốt là **Android 15 (API 35)**. Máy ảo có sẵn dùng để chạy PoC là `VDevice_1` với cấu hình Medium Phone và system image Google Play x86_64. Nhóm ưu tiên quyền ẩn danh, bảo mật lá phiếu, tính duy nhất khi gửi lại và tách dữ liệu hai miền. Sinh trắc học vẫn là yêu cầu của sản phẩm, được lên lịch riêng sau phần bảo mật phiếu. Các phân công và thư viện dưới đây đang chờ duyệt. [Biên bản PoC](poc-results.md)

| Môi trường | Dùng cho việc gì | Bằng chứng cần ghi khi thực nghiệm |
|---|---|---|
| AVD Android 15/API 35 · đợt hiện tại | Thử tạo phong bì, làm mù vé và khôi phục trạng thái giữa các tiến trình. Kiểm cấp/tiêu quyền nguyên tử và header trên bộ thử cục bộ. | Biên bản ghi system image, ABI, phiên bản thư viện, kết quả xác minh chữ ký và số hàng trên DB khi thử cạnh tranh. TLS và log tại ingress sẽ thử trên hệ thống tích hợp. |
| Điện thoại thật · đợt MFA sau | P1/K02 sẽ kiểm khả năng sinh trắc mạnh, việc dùng BiometricPrompt với CryptoObject để ký từng challenge và hành vi khi hủy xác thực. | Khi có máy, ghi mẫu, API, phương thức thực thử và kết quả xác minh chữ ký. Phần cảm biến và bảo vệ khóa phần cứng hiện chưa kiểm thử. |

Android phân hạng sinh trắc theo mức an toàn và hướng dẫn kiểm tra khả năng ngay trên thiết bị. Emulator có điều khiển mô phỏng vân tay. Nguồn đối chiếu ngày 01/12/2026. [Android BiometricPrompt](https://developer.android.com/identity/sign-in/biometric-auth) · [Android Emulator Extended Controls](https://developer.android.com/studio/run/emulator-extended-controls)

**Duyệt cử tri.** Đề xuất dùng danh sách lớp giả lập và giao vai trò cán bộ ghi danh cho một thành viên. Có hai quyết định độc lập: người này được kích hoạt tài khoản và người này đủ điều kiện tham gia cuộc nào. Duyệt theo danh sách đã chuẩn bị cho phép diễn tập cả trường hợp có tài khoản nhưng chưa đủ điều kiện bỏ phiếu.

1. Cán bộ đối chiếu người tham gia với một mã cử tri trong danh sách giả lập. Giao mã kích hoạt tài khoản dùng một lần và duyệt mã liên kết máy riêng theo UC01/02. Ứng dụng dùng sinh trắc của Android để mở khóa ký trên máy. Mẫu vân tay và ảnh khuôn mặt không thuộc hồ sơ cử tri.
2. Cán bộ ghi quyết định đủ điều kiện cho từng cặp cử tri/cuộc. Ví dụ, Lan được duyệt cho cuộc X, Bình có tài khoản nhưng chưa được duyệt cho X. Đến lúc xin vé, dịch vụ cấp kiểm lại tư cách, máy, phiên, giờ và lịch sử cấp dưới khóa giao dịch. Kỳ vọng là chỉ Lan được cấp một vé.
3. Khi đổi máy, cán bộ đối chiếu lại, thu hồi liên kết và phiên cũ, duyệt máy mới. Nếu Lan đã được cấp vé X và mất luôn gói phiếu trước khi nộp thì không cấp vé X thứ hai. Nếu Lan chưa được cấp, vẫn có thể xin khi cuộc mở và còn đủ điều kiện.

**Phân công giữ khóa.** Mỗi cuộc dùng hai cặp khóa riêng phía tổ chức. Bí mật còn lại trên điện thoại phục vụ việc xác thực và chuẩn bị phiếu.

| Bên chịu trách nhiệm | Khóa, quyền và thời điểm sử dụng |
|---|---|
| Điện thoại cử tri | Keystore giữ khóa ký xác thực thiết bị. Ứng dụng tạo khóa AES mới cho mỗi phiếu, mã hóa lựa chọn rồi bọc khóa AES bằng khóa công khai kiểm phiếu. |
| Dịch vụ cấp quyền | Giữ khóa riêng ký mù của cuộc, chỉ ký khi cử tri đạt điều kiện cấp. Cán bộ thao tác qua quyền nghiệp vụ, không cần cầm tệp khóa. Hòm dùng khóa công khai tương ứng để kiểm vé. |
| Người kiểm phiếu | Chỉ định một thành viên khác người quản trị hòm nếu nhân lực cho phép. Người này tạo cặp khóa kiểm phiếu ngoại tuyến trước khi mở, giao khóa công khai để đối chiếu dấu vân tay và giữ khóa riêng cùng bản dự phòng mã hóa. Sau đóng, đối chiếu số phiếu và dấu băm bản chụp với biên bản rồi mới giải mã, kiểm và đếm. |
| Quản trị cuộc và hòm phiếu | Quản trị đóng băng cấu hình, mở/đóng cuộc, bàn giao bản chụp và công bố tổng đã duyệt. Hòm giữ phong bì mã hóa và khóa công khai. Nếu một người đóng nhiều vai trong demo, dùng tài khoản riêng, ghi rõ người đó có thể tiếp cận những dữ liệu nào. |

**Phương án chữ ký mù đưa sang P2.** Đề xuất RSABSSA-SHA384-PSS-Randomized theo RFC 9474. Android mã hóa phiếu sau khi cử tri xác nhận, rồi tạo vé chứa mã cuộc, số vé ngẫu nhiên và dấu băm của phong bì. Android làm mù vé trước khi gửi sang dịch vụ cấp. Dịch vụ kiểm cử tri và ký vé đã làm mù. Android bỏ mù, kiểm chữ ký và gửi vé cùng phong bì sang hòm qua đường riêng. Hòm kiểm chữ ký, dấu băm phong bì và ghi nhận số vé đúng một lần. Gửi lại cùng gói đã nhận sẽ trả lại biên nhận cũ. Số vé do máy chủ tự sinh sẽ dễ lập trình hơn, nhưng dịch vụ cấp khi đó có thể đối chiếu số vé trực tiếp với danh tính.

Đề xuất dùng tiếp `blind-rsa-signatures 0.19.0` cho Android và CIRCL `1.6.5` cho Go. PoC đã ký khớp vector ở phụ lục A.1, hoàn tất vé và phục hồi đúng dữ liệu từ tiến trình Rust mới trên Android. Giai đoạn tích hợp cần kiểm tra JNI, kho chờ mã hóa của ứng dụng và luồng HTTP thật. Nếu cầu nối Rust gặp trở ngại, phương án còn lại là đóng gói CIRCL cho Android theo cùng tiêu chí. [Biên bản PoC](poc-results.md) · [RFC 9474](https://www.rfc-editor.org/rfc/rfc9474.html)

### Phương án khuyến nghị để thử trước

Đề xuất một cuộc giả lập với hai ứng viên, Lan đủ điều kiện và Bình chưa được duyệt. Dùng Kotlin trên Pixel API 35, hai dịch vụ Go và hai kho PostgreSQL có tài khoản truy cập riêng. Dịch vụ cấp giữ khóa ký mù theo cuộc, hòm chỉ có khóa công khai để kiểm vé, người kiểm giữ khóa giải mã ngoại tuyến. Cách phân công này cho phép quan sát riêng ai được cấp, phong bì nào được nhận và kết quả nào được đếm. Quyền truy cập hạ tầng chung, IP và thời điểm vẫn có thể giúp nối hai miền.

| Thứ tự thử | Tình huống quyết định có tiếp tục với phương án hay không |
|---|---|
| 1. P2, tính khả thi của thư viện | Dùng vector RFC 9474 A.1 rồi thử một vé mới giữa Rust trên Android và CIRCL trên Go. Dừng ứng dụng sau khi dịch vụ đã ký nhưng trước khi máy nhận phản hồi. Mở lại trên cùng AVD, dùng dữ liệu chờ để lấy đúng chữ ký mù và hoàn tất vé. Nếu thư viện không hỗ trợ phục hồi qua API công khai, đánh giá cầu nối CIRCL trên Android trước khi tích hợp. |
| 2. P3, phạm vi của vé và bí mật phiếu | Cấp một vé cho phong bì của Lan. Hòm từ chối khi thay phong bì khác vào vé. Với phong bì ban đầu, chỉ người kiểm có khóa để mở. Hòm xác nhận tiếp nhận trước, người kiểm xác thực nội dung sau đóng. |
| 3. P4, tính duy nhất và quyền riêng tư | Dùng dữ liệu định danh thử để duyệt Lan, từ chối Bình. Hai yêu cầu cấp khác nhau của Lan chỉ được một suất. Ngắt phản hồi sau khi hòm đã ghi phiếu rồi gửi lại hai lần đồng thời: mong đợi một hàng phiếu, cùng biên nhận. Rà request và log trên đường nộp để phát hiện token, mã cử tri hoặc mã truy vết dùng chung. |

Ba tình huống trên định hướng phép thử và tiêu chí tích hợp. Các kết quả thành phần đã quan sát nằm trong [biên bản PoC](poc-results.md). Phần sinh trắc trên máy thật được đánh giá trong đợt MFA riêng. Còn phân công cán bộ ghi danh, quản trị cuộc, người giữ khóa và duyệt lựa chọn kỹ thuật.

## Các lựa chọn cần chốt

**Phạm vi bài nộp đã chốt.** Nguyên mẫu Android dùng dữ liệu giả lập, mỗi phiếu chọn một ứng viên, cử tri xem lại và xác nhận lựa chọn trước khi xin cấp quyền, giao diện quản trị tối giản.

**Chính sách mất máy đã chốt.** Mốc quyết định là lúc dịch vụ cấp ghi nhận đã cấp quyền. Nếu sau mốc đó cử tri mất máy và mất gói phiếu trước khi nộp, hệ thống cho khôi phục tài khoản nhưng không cấp vé thay thế cho cuộc đó. Việc đổi máy không hủy quyền đã cấp và không ảnh hưởng phiếu hòm đã nhận.

| Quyết định của nhóm/giảng viên | Đề xuất đưa ra duyệt | Hệ quả nếu chọn khác |
|---|---|---|
| Giao thức cấp quyền | Chữ ký mù gắn quyền với đúng phong bì đã xác nhận. | Nếu cần cho đổi ý sau cấp, có thể ký mù một số vé dùng một lần rồi ràng buộc phiếu lúc nộp. Cần thiết kế thêm cách bảo vệ vé. |
| Danh tính và máy | Đối chiếu trực tiếp, một máy API 30+ hỗ trợ sinh trắc mạnh, cơ sở tin OS. | Nếu cần chứng thực phần cứng từ xa, bổ sung chính sách và nguồn lực P1. |
| Công nghệ và thư viện | Kotlin/Compose, Go và PostgreSQL. Rust 0.19.0/CIRCL 1.6.5 đã liên thông trong PoC trên AVD x86_64. | Cần xác minh JNI, kho chờ và ABI điện thoại khi tích hợp. |
| Tổ chức vận hành và thời hạn đối soát | Hai miền riêng, người giữ khóa ngoại tuyến, cửa sổ đối soát 7 ngày sau công bố. | Nếu thiếu người vận hành độc lập, phải ghi rõ ai có thể đối chiếu hai miền. Thời hạn đối soát quyết định khoảng thời gian còn có thể lấy lại biên nhận. |
| Thực nghiệm vận hành | Kiểm TLS nền tảng và R8 trong bản cơ sở. Pinning/Play Integrity/đánh giá dấu hiệu can thiệp nâng cao tùy lịch và mẫu máy. | Nếu giảng viên bắt buộc pinning hoặc yêu cầu bằng chứng khác, thêm thử xoay pin hoặc chứng thực trong ma trận. |

Bước tiếp theo là duyệt phương án P2–P4 và phân công người vận hành. P1 sẽ được xét khi nhóm quay lại phần MFA. Chuyển sang lập trình sản phẩm khi người dùng chọn phương án và giao nhiệm vụ triển khai.
