package store

import (
	"context"
	"sync"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
)

type InvoiceStore struct {
	mu   sync.RWMutex
	data map[string]models.Invoice
}

func NewInvoiceStore() *InvoiceStore {
	return &InvoiceStore{data: make(map[string]models.Invoice)}
}

func (s *InvoiceStore) Create(ctx context.Context, inv models.Invoice) (models.Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv.ID = NewID()
	inv.CreatedAt = time.Now().UTC()
	inv.UpdatedAt = inv.CreatedAt
	s.data[inv.ID] = inv
	return inv, nil
}

func (s *InvoiceStore) Get(ctx context.Context, id string) (models.Invoice, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.data[id]
	return inv, ok
}

func (s *InvoiceStore) Update(ctx context.Context, id string, inv models.Invoice) (models.Invoice, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Invoice{}, false, nil
	}
	inv.ID = existing.ID
	inv.CreatedAt = existing.CreatedAt
	inv.UpdatedAt = time.Now().UTC()
	s.data[id] = inv
	return inv, true, nil
}

func (s *InvoiceStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *InvoiceStore) List(ctx context.Context) []models.Invoice {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Invoice, 0, len(s.data))
	for _, inv := range s.data {
		out = append(out, inv)
	}
	return out
}
