package main

import (
	"log"
	"net/http"
)

func main() {
	if err := connectDB(); err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Connected to PostgreSQL")

	mux := http.NewServeMux()

	mux.HandleFunc("/api/hello", helloHandler)

	mux.HandleFunc("/api/projects", projectsHandler)
	mux.HandleFunc("/api/models", modelsHandler)
	mux.HandleFunc("/api/datasets", datasetsHandler)

	mux.HandleFunc("/api/experiments", experimentsHandler)
	mux.HandleFunc("/api/experiments/", experimentByIDHandler)

	mux.HandleFunc("/api/reports/experiments", experimentReportHandler)

	handler := corsMiddleware(mux)

	log.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", handler))
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "ML Experiment Tracker API is running",
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS",
		)
		w.Header().Set(
			"Access-Control-Allow-Headers",
			"Content-Type",
		)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
