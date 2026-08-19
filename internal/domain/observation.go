package domain

import (
	"strings"
	"time"
)

// SpeciesName 归一化物种名称：去除首尾空格并转小写。
// 幂等：已是标准小写无空格的名称（如 "oak"）处理后不变，存量观测不受影响。
func SpeciesName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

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
func (o Observation) Review(status ObservationStatus, reviewer, note string, now time.Time) Observation {
	o.Status, o.ReviewedBy, o.ReviewNote, o.UpdatedAt = status, reviewer, note, now
	return o
}
