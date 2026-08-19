package service

import (
	"context"
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/metrics"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
	"time"
)

type SummaryService struct {
	stations     *store.StationRepository
	observations *store.ObservationRepository
}

func NewSummaryService(stations *store.StationRepository, observations *store.ObservationRepository) *SummaryService {
	return &SummaryService{stations: stations, observations: observations}
}
func (s *SummaryService) Build(stationCode string, from, to time.Time) (metrics.Summary, error) {
	return s.BuildContext(context.Background(), stationCode, from, to)
}
func (s *SummaryService) BuildContext(ctx context.Context, stationCode string, from, to time.Time) (metrics.Summary, error) {
	if err := ctx.Err(); err != nil {
		return metrics.Summary{}, err
	}
	if stationCode != "" {
		if _, ok := s.stations.GetStation(stationCode); !ok {
			return metrics.Summary{}, fmt.Errorf("station %q not found", stationCode)
		}
	}
	observations := s.observations.ListObservations(stationCode)
	filtered := make([]domain.Observation, 0, len(observations))
	for _, o := range observations {
		if err := ctx.Err(); err != nil {
			return metrics.Summary{}, err
		}
		if !validate.IsWithin(o.ObservedAt, validate.DateWindow{From: from, To: to}) {
			continue
		}
		filtered = append(filtered, o)
	}
	return metrics.NewSummary(stationCode, from, to, filtered), nil
}
