package store

import (
	"context"
	"sync"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
)

type SubscriptionStore struct {
	mu   sync.RWMutex
	data map[string]models.Subscription
}

func NewSubscriptionStore() *SubscriptionStore {
	return &SubscriptionStore{data: make(map[string]models.Subscription)}
}

func (s *SubscriptionStore) Create(ctx context.Context, sub models.Subscription) (models.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub.ID = NewID()
	sub.CreatedAt = time.Now().UTC()
	sub.UpdatedAt = sub.CreatedAt
	s.data[sub.ID] = sub
	return sub, nil
}

func (s *SubscriptionStore) Get(ctx context.Context, id string) (models.Subscription, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sub, ok := s.data[id]
	return sub, ok
}

func (s *SubscriptionStore) Update(ctx context.Context, id string, sub models.Subscription) (models.Subscription, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Subscription{}, false, nil
	}
	sub.ID = existing.ID
	sub.CreatedAt = existing.CreatedAt
	sub.UpdatedAt = time.Now().UTC()
	s.data[id] = sub
	return sub, true, nil
}

func (s *SubscriptionStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *SubscriptionStore) List(ctx context.Context) []models.Subscription {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Subscription, 0, len(s.data))
	for _, sub := range s.data {
		out = append(out, sub)
	}
	return out
}
