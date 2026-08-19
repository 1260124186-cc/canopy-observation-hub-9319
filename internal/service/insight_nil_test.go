package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
)

func TestInsightBuildWithoutQualityService(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := stations.CreateStation(domain.Station{Code: "canopy-02", Name: "Canopy", Region: "north", Capacity: 10, Status: domain.StationActive}); err != nil {
		t.Fatal(err)
	}
	observations := store.NewObservationRepository(memory)
	samples := store.NewSampleRepository(memory)
	notes := NewNoteService(stations, store.NewNoteRepository(memory))
	insights := NewInsightService(stations, observations, samples, notes, store.NewRegionRepository(), nil)
	report, err := insights.Build("canopy-02", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if report.OpenAlerts != 0 || report.QualityLabel != "clear" {
		t.Fatalf("unexpected empty quality report: %+v", report)
	}
}
