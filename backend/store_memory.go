package main

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryStore é uma implementação de Store que guarda as tarefas em um
// mapa na memória do processo. Os dados são perdidos quando o processo
// termina — isso é intencional para o MVP e documentado no README.
type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]Task),
	}
}

func (s *MemoryStore) GetAll(status string) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		if status == "" || string(t.Status) == status {
			result = append(result, t)
		}
	}

	// Ordena por data de criação para que a UI não receba a lista em
	// ordem aleatória (ordem de mapas em Go não é garantida).
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result
}

func (s *MemoryStore) GetByID(id string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]
	return t, ok
}

func (s *MemoryStore) Create(title, description, status string) Task {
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
	return task
}

func (s *MemoryStore) Update(id, title, description, status string) (Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[id]
	if !ok {
		return Task{}, false
	}

	existing.Title = title
	existing.Description = description
	existing.Status = TaskStatus(status)
	existing.UpdatedAt = time.Now().UTC()

	s.tasks[id] = existing
	return existing, true
}

func (s *MemoryStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return false
	}

	delete(s.tasks, id)
	return true
}