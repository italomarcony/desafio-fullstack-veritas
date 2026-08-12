package main

import (
	"log"
	"net/http"
	"os"
)

// NewRouter monta o roteador completo da aplicação (rotas + middlewares),
// a partir de um Store. É usado tanto por main() quanto pelos testes,
// garantindo que ambos exercitem exatamente o mesmo comportamento de
// roteamento e middleware.
func NewRouter(store Store) http.Handler {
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

	return app
}

func main() {
	store := NewMemoryStore()
	app := NewRouter(store)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("servidor rodando em http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, app); err != nil {
		log.Fatal(err)
	}
}