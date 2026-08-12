package main

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]Task),
	}
}

func (s *MemoryStore) GetAll(status string) ([]Task, error) {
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

func (s *MemoryStore) GetByID(id string) (Task, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	return task, ok, nil
}

func (s *MemoryStore) Create(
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

	return task, nil
}

func (s *MemoryStore) Update(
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

	existing.Title = title
	existing.Description = description
	existing.Status = TaskStatus(status)
	existing.UpdatedAt = time.Now().UTC()

	s.tasks[id] = existing

	return existing, true, nil
}

func (s *MemoryStore) Delete(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return false, nil
	}

	delete(s.tasks, id)

	return true, nil
}
