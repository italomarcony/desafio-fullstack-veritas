package main

import "time"

// TaskStatus representa os valores permitidos para o status de uma tarefa.
// Usar um tipo nomeado (em vez de string pura) evita que qualquer string
// arbitrária seja aceita onde um status é esperado.
type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

// IsValidStatus centraliza a regra de quais strings são status válidos.
// Tanto CreateTask quanto UpdateTask chamam esta função, evitando
// duplicação da regra de validação em múltiplos lugares.
func IsValidStatus(s string) bool {
	switch TaskStatus(s) {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}
