package code

import (
	"sync"
	"time"
)

type MemoryStore struct {
	clients map[string]*Code
	mu      sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		clients: make(map[string]*Code),
	}
}

func (s *MemoryStore) Create(key string, c *Code) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[key] = c
	return nil
}

func (s *MemoryStore) Consume(key string) (*Code, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, ok := s.clients[key]
	if !ok {
		return nil, ErrNotFound
	}
	delete(s.clients, key)
	if time.Now().After(code.ExpiredAt) {
		return nil, ErrNotFound
	}
	return code, nil
}
