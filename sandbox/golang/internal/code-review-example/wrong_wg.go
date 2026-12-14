func runImportTasks(ctx context.Context, tasks []ImportTask) {
	var wg sync.WaitGroup

	for _, t := range tasks {
		go func(task ImportTask) {
			wg.Add(1) // Sai: chạy bên trong goroutine, có thể chạy sau wg.Wait()
			defer wg.Done()

			if err := importSingleTask(ctx, task); err != nil {
				// Lỗi bị nuốt hoàn toàn, caller không biết tác vụ nào fail
				return
			}
		}(t)
	}

	wg.Wait()
}