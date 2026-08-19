package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"time"
)

type StationService struct {
	repo  *store.StationRepository
	clock func() time.Time
}

func NewStationService(repo *store.StationRepository) *StationService {
	return &StationService{repo: repo, clock: time.Now}
}
func (s *StationService) Register(input domain.Station) (domain.Station, error) {
	input.Code = domain.CanonicalStationCode(input.Code)
	if err := validate.Station(input); err != nil {
		return domain.Station{}, err
	}
	now := s.clock()
	input.Status = domain.StationActive
	input.CreatedAt, input.UpdatedAt = now, now
	return s.repo.CreateStation(input)
}
func (s *StationService) List() []domain.Station { return s.repo.ListStations() }
