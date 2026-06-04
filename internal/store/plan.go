package store

import (
	"context"
	"sync"
	"time"

	"github.com/itsmelaxman/go-billing/internal/models"
)

type PlanStore struct {
	mu   sync.RWMutex
	data map[string]models.Plan
}

func NewPlanStore() *PlanStore {
	return &PlanStore{data: make(map[string]models.Plan)}
}

func (s *PlanStore) Create(ctx context.Context, p models.Plan) (models.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = NewID()
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	s.data[p.ID] = p
	return p, nil
}

func (s *PlanStore) Get(ctx context.Context, id string) (models.Plan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.data[id]
	return p, ok
}

func (s *PlanStore) Update(ctx context.Context, id string, p models.Plan) (models.Plan, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.data[id]
	if !ok {
		return models.Plan{}, false, nil
	}
	p.ID = existing.ID
	p.CreatedAt = existing.CreatedAt
	p.UpdatedAt = time.Now().UTC()
	s.data[id] = p
	return p, true, nil
}

func (s *PlanStore) Delete(ctx context.Context, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[id]
	if !ok {
		return false
	}
	delete(s.data, id)
	return true
}

func (s *PlanStore) List(ctx context.Context) []models.Plan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Plan, 0, len(s.data))
	for _, p := range s.data {
		out = append(out, p)
	}
	return out
}
