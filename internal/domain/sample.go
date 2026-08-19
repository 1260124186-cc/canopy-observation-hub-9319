package domain

import "time"

type SampleStatus string

const (
	SampleAccepted SampleStatus = "accepted"
	SampleReview   SampleStatus = "review"
	SampleRejected SampleStatus = "rejected"
)

type Sample struct {
	ID             string        `json:"id"`
	StationCode    string        `json:"station_code"`
	Label          string        `json:"label"`
	CollectedAt    time.Time     `json:"collected_at"`
	TemperatureC   float64       `json:"temperature_c"`
	IntegrityScore float64       `json:"integrity_score"`
	Measurements   []Measurement `json:"measurements,omitempty"`
	Status         SampleStatus  `json:"status"`
	CreatedAt      time.Time     `json:"created_at"`
}

func (s Sample) QualityScore() float64 {
	temperaturePenalty := 0.0
	if s.TemperatureC < 2 || s.TemperatureC > 8 {
		temperaturePenalty = 0.35
	}
	score := s.IntegrityScore - temperaturePenalty
	if score < 0 {
		return 0
	}
	return score
}
func (s Sample) Evaluate() Sample {
	score := s.QualityScore()
	switch {
	case score >= 0.8:
		s.Status = SampleAccepted
	case score >= 0.45:
		s.Status = SampleReview
	default:
		s.Status = SampleRejected
	}
	return s
}

func (s Sample) IsCollectedWithin(from, to time.Time) bool {
	if !from.IsZero() && s.CollectedAt.Before(from) {
		return false
	}
	if !to.IsZero() && !s.CollectedAt.Before(to) {
		return false
	}
	return true
}
