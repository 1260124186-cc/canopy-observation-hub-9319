package metrics

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sort"
	"time"
)

type SpeciesBreakdown struct {
	Species      string    `json:"species"`
	Count        int       `json:"count"`
	Observations int       `json:"observations"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
}

func BuildSpeciesBreakdown(items []domain.Observation) []SpeciesBreakdown {
	groups := map[string]SpeciesBreakdown{}
	for _, item := range items {
		group := groups[item.Species]
		group.Species = item.Species
		group.Count += item.Count
		group.Observations++
		if group.FirstSeen.IsZero() || item.ObservedAt.Before(group.FirstSeen) {
			group.FirstSeen = item.ObservedAt
		}
		if item.ObservedAt.After(group.LastSeen) {
			group.LastSeen = item.ObservedAt
		}
		groups[item.Species] = group
	}
	result := make([]SpeciesBreakdown, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count == result[j].Count {
			return result[i].Species < result[j].Species
		}
		return result[i].Count > result[j].Count
	})
	return result
}
func TopSpecies(items []domain.Observation, limit int) []SpeciesBreakdown {
	if limit < 1 {
		return []SpeciesBreakdown{}
	}
	result := BuildSpeciesBreakdown(items)
	if len(result) > limit {
		return result[:limit]
	}
	return result
}
func CountReviewed(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		if item.IsReviewed() {
			total++
		}
	}
	return total
}
func CountApproved(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		if item.Status == domain.ObservationApproved {
			total++
		}
	}
	return total
}
func CountRejected(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		if item.Status == domain.ObservationRejected {
			total++
		}
	}
	return total
}
func ObservationDays(items []domain.Observation) []string {
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, item := range items {
		key := item.ObservedAt.UTC().Format("2006-01-02")
		if !seen[key] {
			seen[key] = true
			result = append(result, key)
		}
	}
	sort.Strings(result)
	return result
}
