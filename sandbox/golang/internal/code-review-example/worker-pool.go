func runWorkerPool(ctx context.Context, jobs []SyncJob, numWorkers int) {
	jobCh := make(chan SyncJob)
	var wg sync.WaitGroup

	// 1. Chỉ tạo cố định numWorkers goroutine (ví dụ 10 workers thay vì 1,000)
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobCh:
					if !ok {
						return // jobCh đã đóng và hết job -> worker thoát sạch
					}
					_ = processJob(ctx, job)
				}
			}
		}()
	}

	// 2. Đẩy 1,000 jobs vào queue cho các worker chia nhau xử lý
	go func() {
		defer close(jobCh)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case jobCh <- job:
			}
		}
	}()

	wg.Wait()
}