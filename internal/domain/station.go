package domain

import (
	"strings"
	"time"
)

type StationStatus string

const (
	StationActive StationStatus = "active"
	StationPaused StationStatus = "paused"
)

type Station struct {
	ID         string        `json:"id"`
	Code       string        `json:"code"`
	Name       string        `json:"name"`
	Region     string        `json:"region"`
	Latitude   float64       `json:"latitude"`
	Longitude  float64       `json:"longitude"`
	ElevationM int           `json:"elevation_m"`
	Capacity   int           `json:"capacity"`
	Status     StationStatus `json:"status"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

func (s Station) IsActive() bool           { return s.Status == StationActive }
func (s Station) CanAccept(count int) bool { return s.IsActive() && count > 0 && count <= s.Capacity }

func CanonicalStationCode(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func StationSortKey(station Station) string {
	return CanonicalStationCode(station.Code)
}
