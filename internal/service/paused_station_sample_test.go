package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestPausedStationRejectsNewSamples(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := stations.CreateStation(domain.Station{Code: "ridge-11", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 10, Status: domain.StationPaused}); err != nil {
		t.Fatal(err)
	}
	service := NewSampleService(stations, store.NewSampleRepository(memory), store.NewAlertRepository(memory))
	_, err := service.Register(domain.Sample{StationCode: "ridge-11", Label: "core", CollectedAt: time.Now(), TemperatureC: 5, IntegrityScore: 0.9})
	if err == nil {
		t.Fatal("paused station accepted a new sample")
	}
}
