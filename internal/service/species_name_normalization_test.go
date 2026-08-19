package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestObservationStoresCanonicalSpeciesName(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := NewStationService(stations).Register(domain.Station{Code: "ridge-12", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 10}); err != nil {
		t.Fatal(err)
	}
	observations := store.NewObservationRepository(memory)
	created, err := NewObservationService(stations, observations).Record(domain.Observation{StationCode: "ridge-12", Species: " Oak ", Count: 2, ObservedAt: time.Now(), Observer: "Mina"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Species != "oak" {
		t.Fatalf("species = %q, want oak", created.Species)
	}
	summary, err := NewSummaryService(stations, observations).Build("ridge-12", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.SpeciesCount != 1 || len(summary.Species) != 1 || summary.Species[0] != "oak" {
		t.Fatalf("summary species = %#v, want [oak]", summary.Species)
	}
}
