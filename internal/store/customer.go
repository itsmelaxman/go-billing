package store

import (
	"context"
	"sync"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
)

type CustomerStore struct {
	mu     sync.RWMutex
	data   map[string]models.Customer
}

func NewCustomerStore() *CustomerStore {
	return &CustomerStore{data: make(map[string]models.Customer)}
}

func (s *CustomerStore) Create(ctx context.Context, c models.Customer) (models.Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.ID = NewID()
	c.CreatedAt = time.Now().UTC()
	c.UpdatedAt = c.CreatedAt
	s.data[c.ID] = c
	return c, nil
}

func (s *CustomerStore) Get(ctx context.Context, id string) (models.Customer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.data[id]
	return c, ok
}

func (s *CustomerStore) Update(ctx context.Context, id string, c models.Customer) (models.Customer, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Customer{}, false, nil
	}
	c.ID = existing.ID
	c.CreatedAt = existing.CreatedAt
	c.UpdatedAt = time.Now().UTC()
	s.data[id] = c
	return c, true, nil
}

func (s *CustomerStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *CustomerStore) List(ctx context.Context) []models.Customer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Customer, 0, len(s.data))
	for _, c := range s.data {
		out = append(out, c)
	}
	return out
}
