package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
	"time"
)

type SampleService struct {
	stations *store.StationRepository
	samples  *store.SampleRepository
	alerts   *store.AlertRepository
	clock    func() time.Time
}

func NewSampleService(stations *store.StationRepository, samples *store.SampleRepository, alerts *store.AlertRepository) *SampleService {
	return &SampleService{stations: stations, samples: samples, alerts: alerts, clock: time.Now}
}
func (s *SampleService) Register(input domain.Sample) (domain.Sample, error) {
	if err := validate.Sample(input); err != nil {
		return domain.Sample{}, err
	}
	if err := validate.Measurements(input.Measurements); err != nil {
		return domain.Sample{}, err
	}
	if _, ok := s.stations.GetStation(input.StationCode); !ok {
		return domain.Sample{}, fmt.Errorf("station %q not found", input.StationCode)
	}
	input.CreatedAt = s.clock()
	input = input.Evaluate()
	created := s.samples.CreateSample(input)
	if input.Status != domain.SampleAccepted {
		s.alerts.CreateAlert(domain.Alert{Kind: domain.AlertLowSampleQuality, StationCode: input.StationCode, ResourceID: created.ID, Message: "sample requires quality review", Open: true, CreatedAt: s.clock()})
	}
	return created, nil
}
func (s *SampleService) Get(id string) (domain.Sample, error) {
	sample, ok := s.samples.GetSample(id)
	if !ok {
		return domain.Sample{}, fmt.Errorf("sample %q not found", id)
	}
	return sample, nil
}
func (s *SampleService) Alerts(station string) []domain.Alert {
	return s.alerts.ListOpenAlerts(station)
}

func (s *SampleService) ListInWindow(station string, from, to time.Time) []domain.Sample {
	return s.samples.ListSamplesInWindow(station, from, to)
}
