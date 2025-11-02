package storage

import (
	"fmt"
	"sync"
	"time"

	"github.com/just/securepaste/internal/models"
)

type MemoryStore struct {
	data map[string]*models.Paste
	mu   sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]*models.Paste),
	}
}

func (s *MemoryStore) Save(p *models.Paste) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[p.ID] = p
	return nil
}

func (s *MemoryStore) Get(id string) (*models.Paste, error) {
	s.mu.RLock()
	paste, ok := s.data[id]
	s.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	if time.Now().After(paste.ExpiresAt) {
		s.mu.Lock()
		delete(s.data, id)
		s.mu.Unlock()
		return nil, nil
	}

	return paste, nil
}

func (s *MemoryStore) СleanupExpired(interval time.Duration) {
	for {
		time.Sleep(interval)

		s.mu.Lock()
		for id, paste := range s.data {
			if time.Now().After(paste.ExpiresAt) {
				delete(s.data, id)
				fmt.Println("[cleanup] removed expired paste:", id)
			}
		}
		s.mu.Unlock()
	}
}

func (s *MemoryStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, id)
	return nil
}
