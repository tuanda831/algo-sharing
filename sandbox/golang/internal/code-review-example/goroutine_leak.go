func fetchSitePhotos(ctx context.Context, siteIDs []string) []PhotoBatch {
	results := make(chan PhotoBatch) // unbuffered channel

	for _, id := range siteIDs {
		go func(siteID string) {
			batch, err := queryPhotosFromDB(ctx, siteID)
			if err != nil {
				return
			}
			results <- batch // có thể block vĩnh viễn nếu caller đã return do ctx timeout/cancel
		}(id)
	}

	var out []PhotoBatch
	for range siteIDs {
		select {
		case <-ctx.Done():
			return out // thoát sớm, nhưng các goroutine vẫn kẹt ở "results <- batch"
		case b := <-results:
			out = append(out, b)
		}
	}
	
	return out
}

func fetchSitePhotosFix(ctx context.Context, siteIDs []string) []PhotoBatch {
	results := make(chan PhotoBatch) // unbuffered channel

	for _, id := range siteIDs {
		go func(siteID string) { // <-- Goroutine con (worker)
			batch, err := queryPhotosFromDB(ctx, siteID)
			if err != nil {
				return
			}

			select {
			case <-ctx.Done():
				return // <-- Chỉ thoát goroutine con này, KHÔNG thoát main goroutine
			case results <- batch: // <-- Chỉ chạy trên goroutine con này; gửi xong thì kết thúc goroutine con
			}
		}(id)
	}

	var out []PhotoBatch
	for range siteIDs { // <-- Chạy tuần tự trên main goroutine để nhận kết quả
		select {
		case <-ctx.Done():
			return out // <-- Đây mới là chỗ main goroutine thoát sớm
		case b := <-results:
			out = append(out, b)
		}
	}
	return out
}