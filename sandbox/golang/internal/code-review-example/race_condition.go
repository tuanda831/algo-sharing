func countErrorsByCode(ctx context.Context, jobs []SyncJob) map[string]int {
	counts := make(map[string]int)
	var wg sync.WaitGroup

	for _, job := range jobs {
		wg.Add(1)
		go func(j SyncJob) {
			defer wg.Done()
			if err := processJob(ctx, j); err != nil {
				// Data race / fatal error: nhiều goroutine ghi cùng map không đồng bộ
				counts[errCode(err)]++
			}
		}(job)
	}

	wg.Wait()
	return counts
}

func countErrorsByCodeFix(ctx context.Context, jobs []SyncJob) map[string]int {
	counts := make(map[string]int)
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for _, job := range jobs {
		if ctx.Err() != nil {
			break
		}

		wg.Add(1)
		go func(j SyncJob) {
			defer wg.Done()
			if ctx.Err() != nil {
				return
			}

			if err := processJob(ctx, j); err != nil {
				code := errCode(err)
				mu.Lock()
				counts[code]++
				mu.Unlock()
			}
		}(job)
	}

	wg.Wait()
	return counts
}