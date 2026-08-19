package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestSampleRejectsEquivalentMeasurementNames(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := NewStationService(stations).Register(domain.Station{Code: "ridge-7", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 20}); err != nil {
		t.Fatal(err)
	}
	service := NewSampleService(stations, store.NewSampleRepository(memory), store.NewAlertRepository(memory))
	duplicate := domain.Sample{StationCode: "ridge-7", Label: "core-a", CollectedAt: time.Now(), TemperatureC: 5, IntegrityScore: 0.9, Measurements: []domain.Measurement{
		{Name: "pH", Unit: "pH", Value: 7, Lower: 0, Upper: 14},
		{Name: " ph ", Unit: "pH", Value: 7.1, Lower: 0, Upper: 14},
	}}
	if _, err := service.Register(duplicate); err == nil {
		t.Fatal("equivalent measurement names must not be accepted twice")
	}
	created, err := service.Register(domain.Sample{StationCode: "ridge-7", Label: "core-b", CollectedAt: time.Now(), TemperatureC: 5, IntegrityScore: 0.9, Measurements: []domain.Measurement{{Name: " Moisture ", Unit: "%", Value: 42, Lower: 0, Upper: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := created.Measurements[0].Name; got != "moisture" {
		t.Fatalf("measurement name = %q, want moisture", got)
	}
}
