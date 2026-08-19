package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sort"
	"sync"
	"time"
)

type SampleRepository struct {
	mu     sync.RWMutex
	items  map[string]domain.Sample
	memory *Memory
}

func NewSampleRepository(memory *Memory) *SampleRepository {
	return &SampleRepository{items: map[string]domain.Sample{}, memory: memory}
}
func (r *SampleRepository) CreateSample(s domain.Sample) domain.Sample {
	r.mu.Lock()
	defer r.mu.Unlock()
	s.ID = r.memory.NextID("sample")
	r.items[s.ID] = s
	return s
}
func (r *SampleRepository) GetSample(id string) (domain.Sample, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.items[id]
	return s, ok
}

func (r *SampleRepository) ListSamples(station string) []domain.Sample {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Sample, 0, len(r.items))
	for _, sample := range r.items {
		if station == "" || sample.StationCode == station {
			result = append(result, sample)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CollectedAt.Equal(result[j].CollectedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].CollectedAt.Before(result[j].CollectedAt)
	})
	return result
}

func (r *SampleRepository) ListSamplesInWindow(station string, from, to time.Time) []domain.Sample {
	items := r.ListSamples(station)
	result := make([]domain.Sample, 0, len(items))
	for _, sample := range items {
		if sample.IsCollectedWithin(from, to) {
			result = append(result, sample)
		}
	}
	return result
}

func (r *SampleRepository) CountByStatus(station string, status domain.SampleStatus) int {
	count := 0
	for _, sample := range r.ListSamples(station) {
		if sample.Status == status {
			count++
		}
	}
	return count
}
