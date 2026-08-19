package domain

import "time"

func SpeciesName(name string) string { return name }

type ObservationStatus string

const (
	ObservationPending  ObservationStatus = "pending"
	ObservationApproved ObservationStatus = "approved"
	ObservationRejected ObservationStatus = "rejected"
)

type Observation struct {
	ID          string            `json:"id"`
	StationCode string            `json:"station_code"`
	Species     string            `json:"species"`
	Count       int               `json:"count"`
	ObservedAt  time.Time         `json:"observed_at"`
	Observer    string            `json:"observer"`
	Status      ObservationStatus `json:"status"`
	ReviewNote  string            `json:"review_note,omitempty"`
	ReviewedBy  string            `json:"reviewed_by,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (o Observation) IsPending() bool { return o.Status == ObservationPending }
func (o Observation) IsReviewed() bool {
	return o.Status == ObservationApproved || o.Status == ObservationRejected
}
func (o Observation) CanReview() bool { return o.Status == ObservationPending }
func (o Observation) ReviewStatus() string {
	if o.IsReviewed() {
		return "reviewed"
	}
	return "pending"
}
func (o Observation) Review(status ObservationStatus, reviewer, note string, now time.Time) Observation {
	o.Status, o.ReviewedBy, o.ReviewNote, o.UpdatedAt = status, reviewer, note, now
	return o
}
