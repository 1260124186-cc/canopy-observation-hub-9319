package metrics

import (
	"example.com/canopy-observation-hub/internal/domain"
	"testing"
	"time"
)

func TestNewSummary(t *testing.T) {
	result := NewSummary("s", time.Time{}, time.Time{}, []domain.Observation{{Species: "oak", Count: 2, Status: domain.ObservationPending}, {Species: "pine", Count: 1, Status: domain.ObservationApproved}})
	if result.SpeciesCount != 2 || result.TotalIndividuals != 3 || result.PendingCount != 1 {
		t.Fatalf("unexpected summary: %+v", result)
	}
}
