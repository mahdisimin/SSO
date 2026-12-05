package client

import (
	"sync"
)

type MemoryStore struct {
	clients map[string]*Client
	mu      sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		clients: make(map[string]*Client),
	}
}

func (cms *MemoryStore) Create(c *Client) error {
	cms.mu.Lock()
	defer cms.mu.Unlock()
	if _, ok := cms.clients[c.Name]; ok == true {
		return ErrorExists
	}
	cms.clients[c.Name] = c
	return nil
}

func (cms *MemoryStore) FindByID(id string) (Client, error) {
	cms.mu.RLock()
	defer cms.mu.RUnlock()
	cIns, ok := cms.clients[id]
	if ok == false {
		return Client{}, ErrorNotFound
	}
	return *cIns, nil
}

func (cms *MemoryStore) FindByUri(uri string) (Client, error) {
	cms.mu.RLock()
	defer cms.mu.RUnlock()
	cIns, ok := cms.clients[uri]
	if ok == false {
		return Client{}, ErrorNotFound
	}
	return *cIns, nil
}
