package domain

import "time"

type AlertKind string

const (
	AlertLowSampleQuality AlertKind = "low_sample_quality"
	AlertPausedStation    AlertKind = "paused_station"
)

type Alert struct {
	ID          string    `json:"id"`
	Kind        AlertKind `json:"kind"`
	StationCode string    `json:"station_code"`
	ResourceID  string    `json:"resource_id"`
	Message     string    `json:"message"`
	Open        bool      `json:"open"`
	CreatedAt   time.Time `json:"created_at"`
}
