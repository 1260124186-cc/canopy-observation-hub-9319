package validate

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"strings"
)

func Station(s domain.Station) error {
	if strings.TrimSpace(s.Code) == "" {
		return fmt.Errorf("station code is required")
	}
	if len(s.Code) > 32 {
		return fmt.Errorf("station code is too long")
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("station name is required")
	}
	if s.Latitude < -90 || s.Latitude > 90 {
		return fmt.Errorf("latitude is out of range")
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		return fmt.Errorf("longitude is out of range")
	}
	if s.ElevationM < -500 || s.ElevationM > 9000 {
		return fmt.Errorf("elevation is out of range")
	}
	if s.Capacity < 1 || s.Capacity > 10000 {
		return fmt.Errorf("capacity must be between 1 and 10000")
	}
	return nil
}
func StationStatus(status domain.StationStatus) error {
	if status != domain.StationActive && status != domain.StationPaused {
		return fmt.Errorf("unsupported station status %q", status)
	}
	return nil
}

func StationCanCollectSamples(station domain.Station) error {
	if !station.CanCollectSamples() {
		return fmt.Errorf("station %q is paused", station.Code)
	}
	return nil
}
