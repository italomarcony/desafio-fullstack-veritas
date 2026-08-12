package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{
		store: store,
	}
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
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{
		Error: message,
	})
}

// ListTasks trata GET /tasks e GET /tasks?status=todo.
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	if status != "" && !IsValidStatus(status) {
		writeError(
			w,
			http.StatusBadRequest,
			"status inválido: use todo, in_progress ou done",
		)
		return
	}

	tasks, err := h.store.GetAll(status)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"erro ao carregar tarefas",
		)
		return
	}

	writeJSON(w, http.StatusOK, tasks)
}

// GetTask trata GET /tasks/{id}.
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, ok, err := h.store.GetByID(id)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"erro ao buscar tarefa",
		)
		return
	}

	if !ok {
		writeError(
			w,
			http.StatusNotFound,
			"tarefa não encontrada",
		)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// CreateTask trata POST /tasks.
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"corpo da requisição inválido",
		)
		return
	}

	title := strings.TrimSpace(req.Title)

	if title == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"o título é obrigatório",
		)
		return
	}

	status := strings.TrimSpace(req.Status)

	if status == "" {
		status = string(StatusTodo)
	} else if !IsValidStatus(status) {
		writeError(
			w,
			http.StatusBadRequest,
			"status inválido: use todo, in_progress ou done",
		)
		return
	}

	task, err := h.store.Create(
		title,
		strings.TrimSpace(req.Description),
		status,
	)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"erro ao criar tarefa",
		)
		return
	}

	writeJSON(w, http.StatusCreated, task)
}

// UpdateTask trata PUT /tasks/{id}.
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"corpo da requisição inválido",
		)
		return
	}

	title := strings.TrimSpace(req.Title)

	if title == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"o título é obrigatório",
		)
		return
	}

	status := strings.TrimSpace(req.Status)

	if status == "" || !IsValidStatus(status) {
		writeError(
			w,
			http.StatusBadRequest,
			"status inválido: use todo, in_progress ou done",
		)
		return
	}

	task, ok, err := h.store.Update(
		id,
		title,
		strings.TrimSpace(req.Description),
		status,
	)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"erro ao atualizar tarefa",
		)
		return
	}

	if !ok {
		writeError(
			w,
			http.StatusNotFound,
			"tarefa não encontrada",
		)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// DeleteTask trata DELETE /tasks/{id}.
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	deleted, err := h.store.Delete(id)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"erro ao excluir tarefa",
		)
		return
	}

	if !deleted {
		writeError(
			w,
			http.StatusNotFound,
			"tarefa não encontrada",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
