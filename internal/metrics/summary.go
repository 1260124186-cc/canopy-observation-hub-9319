package metrics

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sort"
	"time"
)

type Summary struct {
	StationCode      string     `json:"station_code"`
	From             *time.Time `json:"from,omitempty"`
	To               *time.Time `json:"to,omitempty"`
	ObservationCount int        `json:"observation_count"`
	SpeciesCount     int        `json:"species_count"`
	TotalIndividuals int        `json:"total_individuals"`
	PendingCount     int        `json:"pending_count"`
	Species          []string   `json:"species"`
}

func NewSummary(station string, from, to time.Time, observations []domain.Observation) Summary {
	names := map[string]bool{}
	total, pending := 0, 0
	for _, o := range observations {
		names[domain.SpeciesName(o.Species)] = true
		total += o.Count
		if !o.IsReviewed() {
			pending++
		}
	}
	species := make([]string, 0, len(names))
	for name := range names {
		species = append(species, name)
	}
	sort.Strings(species)
	result := Summary{StationCode: station, ObservationCount: len(observations), SpeciesCount: len(species), TotalIndividuals: total, PendingCount: pending, Species: species}
	if !from.IsZero() {
		result.From = &from
	}
	if !to.IsZero() {
		result.To = &to
	}
	return result
}
