package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestInsightUsesRequestedWindowForSampleQuality(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := NewStationService(stations).Register(domain.Station{Code: "ridge-9", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 10}); err != nil {
		t.Fatal(err)
	}
	samples := store.NewSampleRepository(memory)
	samples.CreateSample(domain.Sample{StationCode: "ridge-9", Label: "inside", CollectedAt: time.Date(2026, 8, 3, 8, 0, 0, 0, time.UTC), TemperatureC: 5, IntegrityScore: 0.9, Status: domain.SampleAccepted})
	samples.CreateSample(domain.Sample{StationCode: "ridge-9", Label: "outside", CollectedAt: time.Date(2026, 8, 5, 8, 0, 0, 0, time.UTC), TemperatureC: 20, IntegrityScore: 0.1, Status: domain.SampleRejected})
	service := NewInsightService(stations, store.NewObservationRepository(memory), samples, NewNoteService(stations, store.NewNoteRepository(memory)), store.NewRegionRepository(), NewQualityService(NewSampleService(stations, samples, store.NewAlertRepository(memory))))
	report, err := service.Build("ridge-9", "2026-08-03", "2026-08-03")
	if err != nil {
		t.Fatal(err)
	}
	if report.Quality.Accepted != 1 || report.Quality.Rejected != 0 {
		t.Fatalf("window quality = %+v, want one accepted sample only", report.Quality)
	}
}
