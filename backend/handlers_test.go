package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestRouter cria um router com um MemoryStore novo e vazio,
// garantindo que cada teste comece do zero, sem interferência de
// tarefas criadas por outros testes.
func newTestRouter() http.Handler {
	store := NewMemoryStore()
	return NewRouter(store)
}

// doRequest é um helper que monta e executa uma requisição HTTP contra
// o router de teste, retornando o ResponseRecorder para inspeção.
func doRequest(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reqBody *bytes.Buffer
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("falha ao serializar body: %v", err)
		}
		reqBody = bytes.NewBuffer(payload)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	return rec
}

func decodeTask(t *testing.T, rec *httptest.ResponseRecorder) Task {
	t.Helper()
	var task Task
	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatalf("falha ao decodificar Task: %v", err)
	}
	return task
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorResponse {
	t.Helper()
	var errResp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
		t.Fatalf("falha ao decodificar errorResponse: %v", err)
	}
	return errResp
}

func TestCreateTask_Valid(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "POST", "/tasks", map[string]string{
		"title":       "Estudar Go",
		"description": "Revisar handlers",
	})

	if rec.Code != http.StatusCreated {
		t.Fatalf("esperado status %d, obtido %d", http.StatusCreated, rec.Code)
	}

	task := decodeTask(t, rec)
	if task.ID == "" {
		t.Error("esperado ID gerado, obtido vazio")
	}
	if task.Title != "Estudar Go" {
		t.Errorf("esperado título 'Estudar Go', obtido '%s'", task.Title)
	}
	if task.Status != StatusTodo {
		t.Errorf("esperado status default 'todo', obtido '%s'", task.Status)
	}
	if task.CreatedAt.IsZero() || task.UpdatedAt.IsZero() {
		t.Error("esperado createdAt e updatedAt preenchidos")
	}
}

func TestCreateTask_EmptyTitle(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "POST", "/tasks", map[string]string{
		"description": "sem título",
	})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado status %d, obtido %d", http.StatusBadRequest, rec.Code)
	}

	errResp := decodeError(t, rec)
	if errResp.Error == "" {
		t.Error("esperado mensagem de erro não vazia")
	}
}

func TestCreateTask_TitleOnlyWhitespace(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "POST", "/tasks", map[string]string{
		"title": "   ",
	})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado status %d, obtido %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateTask_InvalidStatus(t *testing.T) {
	router := newTestRouter()

	invalidStatuses := []string{"fazendo", "pendente", "TODO"}

	for _, status := range invalidStatuses {
		t.Run(status, func(t *testing.T) {
			rec := doRequest(t, router, "POST", "/tasks", map[string]string{
				"title":  "Teste",
				"status": status,
			})

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status '%s': esperado %d, obtido %d", status, http.StatusBadRequest, rec.Code)
			}
		})
	}
}

func TestCreateTask_WhitespaceStatusDefaultsToTodo(t *testing.T) {
	router := newTestRouter()

	// Um status contendo apenas espaços é normalizado pelo TrimSpace e
	// tratado como "não informado" — mesma regra aplicada a título e
	// descrição. Isso é intencional: não há como distinguir "o cliente
	// mandou só espaços" de "o cliente não mandou nada", então tratamos
	// os dois casos de forma idêntica, assumindo o status default.
	rec := doRequest(t, router, "POST", "/tasks", map[string]string{
		"title":  "Teste",
		"status": "   ",
	})

	if rec.Code != http.StatusCreated {
		t.Fatalf("esperado %d, obtido %d", http.StatusCreated, rec.Code)
	}

	task := decodeTask(t, rec)
	if task.Status != StatusTodo {
		t.Errorf("esperado status default 'todo', obtido '%s'", task.Status)
	}
}

func TestListTasks(t *testing.T) {
	router := newTestRouter()

	doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Tarefa 1"})
	doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Tarefa 2", "status": "in_progress"})

	rec := doRequest(t, router, "GET", "/tasks", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado status %d, obtido %d", http.StatusOK, rec.Code)
	}

	var tasks []Task
	if err := json.NewDecoder(rec.Body).Decode(&tasks); err != nil {
		t.Fatalf("falha ao decodificar lista: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("esperado 2 tarefas, obtido %d", len(tasks))
	}
}

func TestListTasks_FilterByStatus(t *testing.T) {
	router := newTestRouter()

	doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Tarefa todo"})
	doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Tarefa progresso", "status": "in_progress"})

	rec := doRequest(t, router, "GET", "/tasks?status=in_progress", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado status %d, obtido %d", http.StatusOK, rec.Code)
	}

	var tasks []Task
	json.NewDecoder(rec.Body).Decode(&tasks)
	if len(tasks) != 1 {
		t.Fatalf("esperado 1 tarefa filtrada, obtido %d", len(tasks))
	}
	if tasks[0].Status != StatusInProgress {
		t.Errorf("esperado status 'in_progress', obtido '%s'", tasks[0].Status)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "GET", "/tasks/id-inexistente", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperado status %d, obtido %d", http.StatusNotFound, rec.Code)
	}
}

func TestUpdateTask_Valid(t *testing.T) {
	router := newTestRouter()

	createRec := doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Original"})
	created := decodeTask(t, createRec)

	rec := doRequest(t, router, "PUT", "/tasks/"+created.ID, map[string]string{
		"title":  "Atualizado",
		"status": "done",
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("esperado status %d, obtido %d", http.StatusOK, rec.Code)
	}

	updated := decodeTask(t, rec)
	if updated.Title != "Atualizado" {
		t.Errorf("esperado título 'Atualizado', obtido '%s'", updated.Title)
	}
	if updated.Status != StatusDone {
		t.Errorf("esperado status 'done', obtido '%s'", updated.Status)
	}
	if !updated.UpdatedAt.After(updated.CreatedAt) && updated.UpdatedAt != updated.CreatedAt {
		t.Error("esperado updatedAt igual ou posterior a createdAt")
	}
}

func TestUpdateTask_EmptyTitle(t *testing.T) {
	router := newTestRouter()

	createRec := doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Original"})
	created := decodeTask(t, createRec)

	rec := doRequest(t, router, "PUT", "/tasks/"+created.ID, map[string]string{
		"status": "done",
	})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado status %d, obtido %d", http.StatusBadRequest, rec.Code)
	}
}

func TestUpdateTask_InvalidStatus(t *testing.T) {
	router := newTestRouter()

	createRec := doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Original"})
	created := decodeTask(t, createRec)

	rec := doRequest(t, router, "PUT", "/tasks/"+created.ID, map[string]string{
		"title":  "Atualizado",
		"status": "invalido",
	})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado status %d, obtido %d", http.StatusBadRequest, rec.Code)
	}
}

func TestUpdateTask_NotFound(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "PUT", "/tasks/id-inexistente", map[string]string{
		"title":  "Teste",
		"status": "todo",
	})

	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperado status %d, obtido %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteTask_Valid(t *testing.T) {
	router := newTestRouter()

	createRec := doRequest(t, router, "POST", "/tasks", map[string]string{"title": "Para excluir"})
	created := decodeTask(t, createRec)

	rec := doRequest(t, router, "DELETE", "/tasks/"+created.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("esperado status %d, obtido %d", http.StatusNoContent, rec.Code)
	}

	getRec := doRequest(t, router, "GET", "/tasks/"+created.ID, nil)
	if getRec.Code != http.StatusNotFound {
		t.Fatalf("esperado 404 após exclusão, obtido %d", getRec.Code)
	}
}

func TestDeleteTask_NotFound(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "DELETE", "/tasks/id-inexistente", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperado status %d, obtido %d", http.StatusNotFound, rec.Code)
	}
}

func TestInvalidMethod_OnTasksCollection(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "DELETE", "/tasks", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("esperado status %d, obtido %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestInvalidMethod_OnTaskItem(t *testing.T) {
	router := newTestRouter()

	rec := doRequest(t, router, "PATCH", "/tasks/qualquer-id", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("esperado status %d, obtido %d", http.StatusMethodNotAllowed, rec.Code)
	}
}
