package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	store := NewMemoryStore()
	handler := NewHandler(store)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", handler.ListTasks)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTask)
	mux.HandleFunc("POST /tasks", handler.CreateTask)
	mux.HandleFunc("PUT /tasks/{id}", handler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", handler.DeleteTask)

	var app http.Handler = mux
	app = CORSMiddleware(app)
	app = LoggingMiddleware(app)
	app = RecoveryMiddleware(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("servidor rodando em http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, app); err != nil {
		log.Fatal(err)
	}
}