package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"sort"
	"sync"
)

type RegionRepository struct {
	mu    sync.RWMutex
	items map[string]domain.Region
}

func NewRegionRepository() *RegionRepository {
	return &RegionRepository{items: map[string]domain.Region{}}
}
func (r *RegionRepository) Put(region domain.Region) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !region.IsUsable() {
		return fmt.Errorf("region is not usable")
	}
	if _, exists := r.items[region.Code]; exists {
		return fmt.Errorf("region %q already exists", region.Code)
	}
	r.items[region.Code] = region
	return nil
}
func (r *RegionRepository) Get(code string) (domain.Region, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	region, ok := r.items[code]
	return region, ok
}
func (r *RegionRepository) All() []domain.Region {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Region, 0, len(r.items))
	for _, region := range r.items {
		if region.IsUsable() {
			result = append(result, region)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Parent == result[j].Parent {
			return result[i].Code < result[j].Code
		}
		return result[i].Parent < result[j].Parent
	})
	return result
}
func (r *RegionRepository) Deactivate(code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	region, ok := r.items[code]
	if !ok {
		return fmt.Errorf("region %q not found", code)
	}
	r.items[code] = region.Deactivate()
	return nil
}
func (r *RegionRepository) Activate(code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	region, ok := r.items[code]
	if !ok {
		return fmt.Errorf("region %q not found", code)
	}
	r.items[code] = region.Activate()
	return nil
}
