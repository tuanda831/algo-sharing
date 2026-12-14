func handleSyncRequest(w http.ResponseWriter, r *http.Request) {
	// Lẽ ra phải dùng r.Context() để hủy sớm khi client ngắt kết nối
	ctx, _ := context.WithTimeout(context.Background(), 3*time.Second)
	// Thiếu cancel() -> giữ timer trong context tree cho tới khi hết 3s

	summary, err := buildDailyReport(ctx, r.URL.Query().Get("project_id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(summary)
}