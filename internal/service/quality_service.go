package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
)

type QualityService struct{ samples *SampleService }

func NewQualityService(samples *SampleService) *QualityService {
	return &QualityService{samples: samples}
}
func (s *QualityService) Evaluate(sample domain.Sample) (domain.Sample, error) {
	if err := validate.QualityPair(sample.IntegrityScore, sample.TemperatureC); err != nil {
		return domain.Sample{}, err
	}
	if sample.Label == "" {
		return domain.Sample{}, fmt.Errorf("sample label is required")
	}
	return sample.Evaluate(), nil
}
func (s *QualityService) IsAcceptable(sample domain.Sample) bool {
	return sample.QualityScore() >= 0.8 && sample.Status == domain.SampleAccepted
}
func (s *QualityService) ReviewNeeded(sample domain.Sample) bool { return sample.QualityScore() < 0.8 }
func (s *QualityService) AlertCount(station string) int          { return len(s.samples.Alerts(station)) }
