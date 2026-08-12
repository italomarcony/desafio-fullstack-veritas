package main

// Store define o contrato de persistência de tarefas. Qualquer mecanismo
// de armazenamento (memória, arquivo JSON, banco de dados) deve implementar
// esta interface. Os handlers dependem apenas desta interface, nunca de
// uma implementação concreta — isso é o que permite trocar o mecanismo
// de persistência sem alterar uma linha de handlers.go.
type Store interface {
	GetAll(status string) ([]Task, error)
	GetByID(id string) (Task, bool, error)
	Create(title, description, status string) (Task, error)
	Update(id, title, description, status string) (Task, bool, error)
	Delete(id string) (bool, error)
}
