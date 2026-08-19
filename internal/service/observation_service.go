package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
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
	now := s.clock()
	// 在存储层临界区内完成"检查 pending + 写入"，避免并发审核互相覆盖
	return s.observations.Review(id, func(current domain.Observation) (domain.Observation, error) {
		if !current.IsPending() {
			return domain.Observation{}, fmt.Errorf("observation %q is already reviewed", id)
		}
		return current.Review(status, reviewer, note, now), nil
	})
}
func (s *ObservationService) List(station string) []domain.Observation {
	return s.observations.ListObservations(station)
}
