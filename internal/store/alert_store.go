package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sync"
)

type AlertRepository struct {
	mu     sync.RWMutex
	items  map[string]domain.Alert
	memory *Memory
}

func NewAlertRepository(memory *Memory) *AlertRepository {
	return &AlertRepository{items: map[string]domain.Alert{}, memory: memory}
}
func (r *AlertRepository) CreateAlert(a domain.Alert) domain.Alert {
	r.mu.Lock()
	defer r.mu.Unlock()
	a.ID = r.memory.NextID("alert")
	r.items[a.ID] = a
	return a
}
func (r *AlertRepository) ListOpenAlerts(station string) []domain.Alert {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Alert, 0)
	for _, a := range r.items {
		if a.Open && (station == "" || a.StationCode == station) {
			result = append(result, a)
		}
	}
	return result
}
