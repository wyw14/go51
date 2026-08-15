package registry

import (
	"errors"
	"example.com/go51/lease"
)

var ErrNotFound = errors.New("leasestore item not found")

func (s *Store) Update(id string, fn func(*lease.LeaseRecord) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
