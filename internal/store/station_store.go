package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"sort"
	"sync"
)

type StationRepository struct {
	mu     sync.RWMutex
	byCode map[string]domain.Station
	memory *Memory
}

func NewStationRepository(memory *Memory) *StationRepository {
	return &StationRepository{byCode: map[string]domain.Station{}, memory: memory}
}
func (r *StationRepository) CreateStation(s domain.Station) (domain.Station, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byCode[s.Code]; ok {
		return domain.Station{}, fmt.Errorf("station %q already exists", s.Code)
	}
	s.ID = r.memory.NextID("station")
	r.byCode[s.Code] = s
	return s, nil
}
func (r *StationRepository) GetStation(code string) (domain.Station, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byCode[code]
	return s, ok
}
func (r *StationRepository) ListStations() []domain.Station {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Station, 0, len(r.byCode))
	for _, s := range r.byCode {
		result = append(result, s)
	}
	sort.Slice(result, func(i, j int) bool {
		left := domain.StationSortKey(result[i])
		right := domain.StationSortKey(result[j])
		if left == right {
			return result[i].ID < result[j].ID
		}
		return left < right
	})
	return result
}
