package validate

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
	"strings"
	"time"
)

func Observation(o domain.Observation) error {
	if strings.TrimSpace(o.StationCode) == "" {
		return fmt.Errorf("station code is required")
	}
	if domain.SpeciesName(o.Species) == "" {
		return fmt.Errorf("species is required")
	}
	if len(o.Species) > 160 {
		return fmt.Errorf("species is too long")
	}
	if o.Count < 1 || o.Count > 1000000 {
		return fmt.Errorf("count must be positive and bounded")
	}
	if o.ObservedAt.IsZero() || o.ObservedAt.After(time.Now().Add(24*time.Hour)) {
		return fmt.Errorf("observed_at is invalid")
	}
	if strings.TrimSpace(o.Observer) == "" {
		return fmt.Errorf("observer is required")
	}
	return nil
}
func Review(status domain.ObservationStatus, reviewer string) error {
	if err := RequireOneOf(string(status), string(domain.ObservationApproved), string(domain.ObservationRejected)); err != nil {
		return fmt.Errorf("review status must be approved or rejected")
	}
	if strings.TrimSpace(reviewer) == "" {
		return fmt.Errorf("reviewer is required")
	}
	return nil
}
