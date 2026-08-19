package validate

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"strings"
)

func Sample(s domain.Sample) error {
	if strings.TrimSpace(s.StationCode) == "" {
		return fmt.Errorf("station code is required")
	}
	if strings.TrimSpace(s.Label) == "" {
		return fmt.Errorf("sample label is required")
	}
	if s.CollectedAt.IsZero() {
		return fmt.Errorf("collected_at is required")
	}
	if s.TemperatureC < -80 || s.TemperatureC > 80 {
		return fmt.Errorf("temperature is out of range")
	}
	if s.IntegrityScore < 0 || s.IntegrityScore > 1 {
		return fmt.Errorf("integrity_score must be between 0 and 1")
	}
	return nil
}
