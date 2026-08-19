package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"sort"
	"sync"
)

type ObservationRepository struct {
	mu     sync.RWMutex
	items  map[string]domain.Observation
	memory *Memory
}

func NewObservationRepository(memory *Memory) *ObservationRepository {
	return &ObservationRepository{items: map[string]domain.Observation{}, memory: memory}
}
func (r *ObservationRepository) CreateObservation(o domain.Observation) domain.Observation {
	r.mu.Lock()
	defer r.mu.Unlock()
	o.ID = r.memory.NextID("observation")
	r.items[o.ID] = o
	return o
}
func (r *ObservationRepository) GetObservation(id string) (domain.Observation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.items[id]
	return o, ok
}
func (r *ObservationRepository) Replace(o domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[o.ID]
	if !ok {
		return fmt.Errorf("observation %q not found", o.ID)
	}
	if current.ID != o.ID {
		return fmt.Errorf("observation identity changed")
	}
	if current.Status != domain.ObservationPending {
		return fmt.Errorf("observation %q is already reviewed", o.ID)
	}
	if o.Status == domain.ObservationApproved && o.ReviewedBy == "" {
		return fmt.Errorf("approved observation needs reviewer")
	}
	r.items[o.ID] = o
	return nil
}
func (r *ObservationRepository) Review(id string, update func(domain.Observation) (domain.Observation, error)) (domain.Observation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[id]
	if !ok {
		return domain.Observation{}, fmt.Errorf("observation %q not found", id)
	}
	if current.ReviewStatus() != "pending" {
		return domain.Observation{}, fmt.Errorf("observation %q is already reviewed", id)
	}
	updated, err := update(current)
	if err != nil {
		return domain.Observation{}, err
	}
	r.items[id] = updated
	return updated, nil
}
func (r *ObservationRepository) ListObservations(station string) []domain.Observation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Observation, 0)
	for _, o := range r.items {
		if station == "" || o.StationCode == station {
			result = append(result, o)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ObservedAt.Before(result[j].ObservedAt) })
	return result
}
