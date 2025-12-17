func setupRouter() http.Handler {
	mux := http.NewServeMux()

	// ⬇️ ДОБАВИТЬ ЭТО
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// ⬇️ существующие эндпоинты
	// mux.HandleFunc("/alerts", ...)
	// mux.HandleFunc("/metrics", ...)

	return mux
}
