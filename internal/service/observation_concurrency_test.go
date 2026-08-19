package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"sync"
	"testing"
	"time"
)

func TestConcurrentReviewOnlyOneTransition(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	station, err := stations.CreateStation(domain.Station{Code: "canopy-01", Name: "Canopy", Region: "north", Capacity: 10, Status: domain.StationActive})
	if err != nil || station.ID == "" {
		t.Fatalf("station setup failed: %v", err)
	}
	observations := store.NewObservationRepository(memory)
	service := NewObservationService(stations, observations)
	o, err := service.Record(domain.Observation{StationCode: "canopy-01", Species: "oak", Count: 1, ObservedAt: time.Now(), Observer: "field"})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, reviewer := range []string{"r1", "r2"} {
		wg.Add(1)
		go func(reviewer string) {
			defer wg.Done()
			_, reviewErr := service.Review(o.ID, domain.ObservationApproved, reviewer, "ok")
			results <- reviewErr
		}(reviewer)
	}
	wg.Wait()
	close(results)
	successes := 0
	for reviewErr := range results {
		if reviewErr == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one successful review, got %d", successes)
	}
}
