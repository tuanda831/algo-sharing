# Checklist 4 tầng khi review code

## Tầng 1: Concurrency & Lifecycle (Rủi ro cao nhất)

- [] Goroutine leak: Mỗi go func() sinh ra có lối thoát rõ ràng không? Có bị kẹt vĩnh viễn khi ctx.Done() xảy ra hoặc khi channel không bao giờ được đóng/nhận?
- [] Context propagation: context.Context có được truyền xuyên suốt xuống I/O, DB, HTTP client, gRPC không? Có dùng context.Background() nhầm chỗ trong request handler không? Có gọi cancel() khi dùng context.WithTimeout / context.WithCancel không?
- [] Data race & Shared state: Biến/map/slice chia sẻ giữa nhiều goroutine có được bảo vệ bằng sync.Mutex / sync.RWMutex / atomic hay truyền qua channel không? (Nhớ nhắc tới go test -race).
- [] WaitGroup & Error handling: wg.Add(1) có được gọi trước go func() (không phải bên trong goroutine) không? Lỗi trong goroutine có bị nuốt mất không?

---
## Tầng 2: Error Handling, Boundaries & Reliability

- [] Wrap & Sentinel errors: Lỗi trả về có ngữ cảnh đủ rõ không (fmt.Errorf("failed to get user %d: %w", id, err))? Có dùng errors.Is / errors.As thay vì so sánh chuỗi hoặc == sai chỗ không?
- [] Nil safety & Resource cleanup: Có nguy cơ nil pointer dereference khi map chưa khởi tạo, interface chứa typed nil, hoặc response/rows/file chưa defer close() không?
- [] Timeouts & Retries: Các lời gọi mạng/DB/queue có timeout tường minh không? Có retry không có backoff/jitter hoặc retry trên lỗi không thể phục hồi (như 400 Bad Request) không?

---
## Tầng 3: Correctness, Performance & Idiomatic Go
- [] Slice & Map pitfalls: Có append vào slice chung bị ghi đè backing array (a[:k]) không? Có pre-allocate capacity (make([]T, 0, n)) cho vòng lặp lớn không? Có đọc/ghi map không an toàn hoặc làm phình map lớn rồi không giải phóng không?
- [] Memory & Allocations: Có tạo quá nhiều allocation không cần thiết trong hot path (ép kiểu string([]byte) liên tục, log dư thừa trong vòng lặp, dùng reflection/interface quá mức khi không cần)?
- [] Idiomatic Go & Simplicity: Early return để tránh lồng if/else sâu? Interface có được định nghĩa ở phía consumer và giữ nhỏ gọn không? Tên biến/hàm có rõ nghĩa, đúng chuẩn Go không?

---
## Tầng 4: Business Logic, Security & Testability
- [] Logic có bám sát yêu cầu nghiệp vụ và xử lý đủ edge case (input rỗng, giá trị biên, trùng lặp/idempotency)?
- [] Có rò rỉ dữ liệu nhạy cảm (token, PII, secret) ra log hoặc response không? Có SQL injection, path traversal, SSRF hay thiếu kiểm tra quyền không?
- [] Code có dễ viết unit test / mock dependencies không, hay bị gắn cứng với global state / concrete client?