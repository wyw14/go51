package registry

import (
	"sync"
	"example.com/go51/lease"
)

type Store struct {
	mu sync.RWMutex
	items map[string]lease.LeaseRecord
}

func New() *Store { return &Store{items: make(map[string]lease.LeaseRecord)} }

func (s *Store) Save(e lease.LeaseRecord) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (lease.LeaseRecord, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
