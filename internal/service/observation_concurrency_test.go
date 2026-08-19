package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"strings"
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
	conflicts := 0
	for reviewErr := range results {
		if reviewErr == nil {
			successes++
		} else if strings.Contains(reviewErr.Error(), "already reviewed") {
			// 后到的审核员必须拿到明确的"已审核"提示，而不是被静默覆盖
			conflicts++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one successful review, got %d", successes)
	}
	if conflicts != 1 {
		t.Fatalf("expected one already-reviewed conflict, got %d", conflicts)
	}
	// 最终记录保留先到审核人的信息，未被后到者覆盖
	final, _ := service.Get(o.ID)
	if !final.IsReviewed() || final.ReviewedBy == "" {
		t.Fatalf("final observation not reviewed correctly: %+v", final)
	}
}
