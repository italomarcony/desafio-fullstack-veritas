package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type JSONFileStore struct {
	mu       sync.RWMutex
	tasks    map[string]Task
	filePath string
}

func NewJSONFileStore(filePath string) (*JSONFileStore, error) {
	store := &JSONFileStore{
		tasks:    make(map[string]Task),
		filePath: filePath,
	}

	if err := store.load(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *JSONFileStore) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return fmt.Errorf("ler arquivo de tarefas: %w", err)
	}

	if len(data) == 0 {
		return nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return fmt.Errorf("decodificar arquivo de tarefas: %w", err)
	}

	for _, task := range tasks {
		if task.ID == "" {
			return errors.New("arquivo de tarefas contém ID vazio")
		}

		if !IsValidStatus(string(task.Status)) {
			return fmt.Errorf(
				"arquivo de tarefas contém status inválido: %s",
				task.Status,
			)
		}

		s.tasks[task.ID] = task
	}

	return nil
}

func (s *JSONFileStore) GetAll(status string) ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Task, 0, len(s.tasks))

	for _, task := range s.tasks {
		if status == "" || string(task.Status) == status {
			result = append(result, task)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (s *JSONFileStore) GetByID(id string) (Task, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	return task, ok, nil
}

func (s *JSONFileStore) Create(
	title string,
	description string,
	status string,
) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()

	task := Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: description,
		Status:      TaskStatus(status),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.tasks[task.ID] = task

	if err := s.saveLocked(); err != nil {
		delete(s.tasks, task.ID)
		return Task{}, fmt.Errorf("salvar tarefa criada: %w", err)
	}

	return task, nil
}

func (s *JSONFileStore) Update(
	id string,
	title string,
	description string,
	status string,
) (Task, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[id]
	if !ok {
		return Task{}, false, nil
	}

	updated := existing
	updated.Title = title
	updated.Description = description
	updated.Status = TaskStatus(status)
	updated.UpdatedAt = time.Now().UTC()

	s.tasks[id] = updated

	if err := s.saveLocked(); err != nil {
		s.tasks[id] = existing
		return Task{}, false, fmt.Errorf("salvar tarefa atualizada: %w", err)
	}

	return updated, true, nil
}

func (s *JSONFileStore) Delete(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[id]
	if !ok {
		return false, nil
	}

	delete(s.tasks, id)

	if err := s.saveLocked(); err != nil {
		s.tasks[id] = existing
		return false, fmt.Errorf("salvar exclusão da tarefa: %w", err)
	}

	return true, nil
}

func (s *JSONFileStore) saveLocked() error {
	tasks := make([]Task, 0, len(s.tasks))

	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
	})

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("serializar tarefas: %w", err)
	}

	data = append(data, '\n')

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("criar diretório do arquivo: %w", err)
	}

	tempFile, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("criar arquivo temporário: %w", err)
	}

	tempPath := tempFile.Name()
	success := false

	defer func() {
		tempFile.Close()

		if !success {
			os.Remove(tempPath)
		}
	}()

	if _, err := tempFile.Write(data); err != nil {
		return fmt.Errorf("escrever arquivo temporário: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("sincronizar arquivo temporário: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("fechar arquivo temporário: %w", err)
	}

	if err := os.Rename(tempPath, s.filePath); err != nil {
		// No Windows, a substituição de um arquivo existente pode falhar.
		// Removemos o destino e tentamos renomear novamente.
		if removeErr := os.Remove(s.filePath); removeErr != nil &&
			!errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("substituir arquivo de tarefas: %w", err)
		}

		if retryErr := os.Rename(tempPath, s.filePath); retryErr != nil {
			return fmt.Errorf("renomear arquivo temporário: %w", retryErr)
		}
	}

	success = true
	return nil
}
