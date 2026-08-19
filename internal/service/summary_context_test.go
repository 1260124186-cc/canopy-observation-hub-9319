package service

import (
	"context"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestSummaryHonorsCanceledContext(t *testing.T) {
	stations := store.NewStationRepository(&store.Memory{})
	summary := NewSummaryService(stations, store.NewObservationRepository(&store.Memory{}))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := summary.BuildContext(ctx, "", time.Time{}, time.Time{}); err == nil {
		t.Fatal("expected cancellation error")
	}
}
