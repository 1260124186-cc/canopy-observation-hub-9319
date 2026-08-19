package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
	"strings"
	"time"
)

type ObservationService struct {
	stations     *store.StationRepository
	observations *store.ObservationRepository
	clock        func() time.Time
}

func NewObservationService(stations *store.StationRepository, observations *store.ObservationRepository) *ObservationService {
	return &ObservationService{stations: stations, observations: observations, clock: time.Now}
}
func (s *ObservationService) Record(input domain.Observation) (domain.Observation, error) {
	input.Species = domain.SpeciesName(input.Species)
	input.Observer = strings.TrimSpace(input.Observer)
	if err := validate.Observation(input); err != nil {
		return domain.Observation{}, err
	}
	station, ok := s.stations.GetStation(input.StationCode)
	if !ok {
		return domain.Observation{}, fmt.Errorf("station %q not found", input.StationCode)
	}
	if !station.IsActive() {
		return domain.Observation{}, fmt.Errorf("station %q is paused", input.StationCode)
	}
	if !station.CanAccept(input.Count) {
		return domain.Observation{}, fmt.Errorf("observation count exceeds station capacity")
	}
	input.Status = domain.ObservationPending
	input.CreatedAt, input.UpdatedAt = s.clock(), s.clock()
	return s.observations.CreateObservation(input), nil
}
func (s *ObservationService) Get(id string) (domain.Observation, error) {
	o, ok := s.observations.GetObservation(id)
	if !ok {
		return domain.Observation{}, fmt.Errorf("observation %q not found", id)
	}
	return o, nil
}
func (s *ObservationService) Review(id string, status domain.ObservationStatus, reviewer, note string) (domain.Observation, error) {
	if err := validate.Review(status, reviewer); err != nil {
		return domain.Observation{}, err
	}
	if len(note) > 500 {
		return domain.Observation{}, fmt.Errorf("review note is too long")
	}
	o, ok := s.observations.GetObservation(id)
	if !ok {
		return domain.Observation{}, fmt.Errorf("observation %q not found", id)
	}
	if !o.IsPending() {
		return domain.Observation{}, fmt.Errorf("observation %q is already reviewed", id)
	}
	reviewed := o.Review(status, reviewer, note, s.clock())
	if err := s.observations.Replace(reviewed); err != nil {
		return domain.Observation{}, err
	}
	return reviewed, nil
}
func (s *ObservationService) List(station string) []domain.Observation {
	return s.observations.ListObservations(station)
}
