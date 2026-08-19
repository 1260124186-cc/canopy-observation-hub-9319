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
	// 保存前统一测量名称，避免 "pH" 与 " ph " 在洞察报告中重复展示。
	for i := range input.Measurements {
		input.Measurements[i].Name = domain.NormalizeMeasurementName(input.Measurements[i].Name)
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
