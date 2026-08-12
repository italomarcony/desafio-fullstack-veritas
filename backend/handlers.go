package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler agrupa as dependências necessárias para processar requisições
// HTTP relacionadas a tarefas. Ele depende da interface Store, não de
// uma implementação concreta.
type Handler struct {
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

type errorResponse struct {
	Error string `json:"error"`
}

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type updateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// ListTasks trata GET /tasks e GET /tasks?status=todo
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	if status != "" && !IsValidStatus(status) {
		writeError(w, http.StatusBadRequest, "status inválido: use todo, in_progress ou done")
		return
	}

	tasks := h.store.GetAll(status)
	writeJSON(w, http.StatusOK, tasks)
}

// GetTask trata GET /tasks/{id}
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, ok := h.store.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "tarefa não encontrada")
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// CreateTask trata POST /tasks
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "o título é obrigatório")
		return
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = string(StatusTodo)
	} else if !IsValidStatus(status) {
		writeError(w, http.StatusBadRequest, "status inválido: use todo, in_progress ou done")
		return
	}

	task := h.store.Create(title, strings.TrimSpace(req.Description), status)
	writeJSON(w, http.StatusCreated, task)
}

// UpdateTask trata PUT /tasks/{id}
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "o título é obrigatório")
		return
	}

	status := strings.TrimSpace(req.Status)
	if status == "" || !IsValidStatus(status) {
		writeError(w, http.StatusBadRequest, "status inválido: use todo, in_progress ou done")
		return
	}

	task, ok := h.store.Update(id, title, strings.TrimSpace(req.Description), status)
	if !ok {
		writeError(w, http.StatusNotFound, "tarefa não encontrada")
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// DeleteTask trata DELETE /tasks/{id}
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if !h.store.Delete(id) {
		writeError(w, http.StatusNotFound, "tarefa não encontrada")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}