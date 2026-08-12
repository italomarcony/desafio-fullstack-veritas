package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONFileStore_PersistsCreatedTask(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "tasks.json")

	store, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao criar JSONFileStore: %v", err)
	}

	created, err := store.Create(
		"Tarefa persistente",
		"Deve sobreviver ao restart",
		string(StatusTodo),
	)
	if err != nil {
		t.Fatalf("erro ao criar tarefa: %v", err)
	}

	reloadedStore, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao recarregar JSONFileStore: %v", err)
	}

	found, ok, err := reloadedStore.GetByID(created.ID)
	if err != nil {
		t.Fatalf("erro ao buscar tarefa recarregada: %v", err)
	}

	if !ok {
		t.Fatal("tarefa não foi encontrada após recarregar o arquivo")
	}

	if found.ID != created.ID {
		t.Errorf("ID diferente: esperado %q, obtido %q", created.ID, found.ID)
	}

	if found.Title != created.Title {
		t.Errorf("título diferente: esperado %q, obtido %q", created.Title, found.Title)
	}

	if found.Description != created.Description {
		t.Errorf(
			"descrição diferente: esperado %q, obtido %q",
			created.Description,
			found.Description,
		)
	}

	if found.Status != created.Status {
		t.Errorf(
			"status diferente: esperado %q, obtido %q",
			created.Status,
			found.Status,
		)
	}
}

func TestJSONFileStore_PersistsUpdate(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "tasks.json")

	store, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao criar JSONFileStore: %v", err)
	}

	created, err := store.Create(
		"Tarefa original",
		"Descrição original",
		string(StatusTodo),
	)
	if err != nil {
		t.Fatalf("erro ao criar tarefa: %v", err)
	}

	updated, ok, err := store.Update(
		created.ID,
		"Tarefa atualizada",
		"Descrição atualizada",
		string(StatusInProgress),
	)
	if err != nil {
		t.Fatalf("erro ao atualizar tarefa: %v", err)
	}

	if !ok {
		t.Fatal("tarefa deveria existir para ser atualizada")
	}

	if updated.Title != "Tarefa atualizada" {
		t.Errorf("título atualizado incorreto: %q", updated.Title)
	}

	reloadedStore, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao recarregar JSONFileStore: %v", err)
	}

	found, ok, err := reloadedStore.GetByID(created.ID)
	if err != nil {
		t.Fatalf("erro ao buscar tarefa atualizada: %v", err)
	}

	if !ok {
		t.Fatal("tarefa atualizada não foi encontrada após reload")
	}

	if found.Title != "Tarefa atualizada" {
		t.Errorf(
			"título persistido incorreto: esperado %q, obtido %q",
			"Tarefa atualizada",
			found.Title,
		)
	}

	if found.Status != StatusInProgress {
		t.Errorf(
			"status persistido incorreto: esperado %q, obtido %q",
			StatusInProgress,
			found.Status,
		)
	}
}

func TestJSONFileStore_PersistsDelete(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "tasks.json")

	store, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao criar JSONFileStore: %v", err)
	}

	created, err := store.Create(
		"Tarefa para excluir",
		"",
		string(StatusTodo),
	)
	if err != nil {
		t.Fatalf("erro ao criar tarefa: %v", err)
	}

	deleted, err := store.Delete(created.ID)
	if err != nil {
		t.Fatalf("erro ao excluir tarefa: %v", err)
	}

	if !deleted {
		t.Fatal("a tarefa deveria ter sido excluída")
	}

	reloadedStore, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("erro ao recarregar JSONFileStore: %v", err)
	}

	_, ok, err := reloadedStore.GetByID(created.ID)
	if err != nil {
		t.Fatalf("erro ao buscar tarefa excluída: %v", err)
	}

	if ok {
		t.Fatal("tarefa excluída ainda existe após recarregar o arquivo")
	}
}

func TestJSONFileStore_MissingFileStartsEmpty(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "tasks.json")

	store, err := NewJSONFileStore(filePath)
	if err != nil {
		t.Fatalf("arquivo inexistente deveria iniciar vazio: %v", err)
	}

	tasks, err := store.GetAll("")
	if err != nil {
		t.Fatalf("erro ao listar tarefas: %v", err)
	}

	if len(tasks) != 0 {
		t.Fatalf("esperado store vazio, obtidas %d tarefas", len(tasks))
	}
}

func TestJSONFileStore_InvalidJSONReturnsError(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "tasks.json")

	content := []byte(`{"invalid": "structure"}`)

	if err := writeTestFile(filePath, content); err != nil {
		t.Fatalf("erro ao preparar arquivo inválido: %v", err)
	}

	_, err := NewJSONFileStore(filePath)
	if err == nil {
		t.Fatal("esperado erro ao carregar JSON inválido")
	}
}

func writeTestFile(filePath string, content []byte) error {
	return os.WriteFile(filePath, content, 0644)
}
