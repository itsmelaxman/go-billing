package store

import (
	"context"
	"sync"
	"time"
	
	"github.com/itsmelaxman/go-billing/internal/models"
)

type RefundStore struct {
	mu   sync.RWMutex
	data map[string]models.Refund
}

func NewRefundStore() *RefundStore {
	return &RefundStore{data: make(map[string]models.Refund)}
}

func (s *RefundStore) Create(ctx context.Context, r models.Refund) (models.Refund, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.ID = NewID()
	r.CreatedAt = time.Now().UTC()
	r.UpdatedAt = r.CreatedAt
	s.data[r.ID] = r
	return r, nil
}

func (s *RefundStore) Get(ctx context.Context, id string) (models.Refund, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.data[id]
	return r, ok
}

func (s *RefundStore) Update(ctx context.Context, id string, r models.Refund) (models.Refund, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Refund{}, false, nil
	}
	r.ID = existing.ID
	r.CreatedAt = existing.CreatedAt
	r.UpdatedAt = time.Now().UTC()
	s.data[id] = r
	return r, true, nil
}

func (s *RefundStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *RefundStore) List(ctx context.Context) []models.Refund {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Refund, 0, len(s.data))
	for _, r := range s.data {
		out = append(out, r)
	}
	return out
}
