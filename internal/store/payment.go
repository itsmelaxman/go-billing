package store

import (
	"context"
	"sync"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
)

type PaymentStore struct {
	mu   sync.RWMutex
	data map[string]models.Payment
}

func NewPaymentStore() *PaymentStore {
	return &PaymentStore{data: make(map[string]models.Payment)}
}

func (s *PaymentStore) Create(ctx context.Context, p models.Payment) (models.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = NewID()
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	s.data[p.ID] = p
	return p, nil
}

func (s *PaymentStore) Get(ctx context.Context, id string) (models.Payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.data[id]
	return p, ok
}

func (s *PaymentStore) Update(ctx context.Context, id string, p models.Payment) (models.Payment, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Payment{}, false, nil
	}
	p.ID = existing.ID
	p.CreatedAt = existing.CreatedAt
	p.UpdatedAt = time.Now().UTC()
	s.data[id] = p
	return p, true, nil
}

func (s *PaymentStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *PaymentStore) List(ctx context.Context) []models.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Payment, 0, len(s.data))
	for _, p := range s.data {
		out = append(out, p)
	}
	return out
}
