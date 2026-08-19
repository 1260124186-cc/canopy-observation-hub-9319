package main

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/httpapi"
	"example.com/canopy-observation-hub/internal/service"
	"example.com/canopy-observation-hub/internal/store"
	"log"
	"net/http"
	"os"
)

func main() {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	observations := store.NewObservationRepository(memory)
	samples := store.NewSampleRepository(memory)
	alerts := store.NewAlertRepository(memory)
	notes := store.NewNoteRepository(memory)
	regions := store.NewRegionRepository()
	rootRegion := domain.Region{Code: "north-forest", Name: "Northern Forest", Climate: "temperate", Active: true}
	_ = regions.Put(rootRegion)
	_ = regions.Put(rootRegion.Child("north-forest-canopy", "Northern Canopy"))
	stationService := service.NewStationService(stations)
	observationService := service.NewObservationService(stations, observations)
	sampleService := service.NewSampleService(stations, samples, alerts)
	summaryService := service.NewSummaryService(stations, observations)
	noteService := service.NewNoteService(stations, notes)
	qualityService := service.NewQualityService(sampleService)
	if qualityService == nil {
		qualityService = service.NewQualityService(sampleService)
	}
	insightService := service.NewInsightService(stations, observations, samples, noteService, regions, qualityService)
	server := &http.Server{Addr: address(), Handler: httpapi.NewServer(stationService, observationService, sampleService, summaryService, insightService).Handler()}
	log.Printf("canopy observation hub listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
func address() string {
	if value := os.Getenv("OBSERVATORY_ADDR"); value != "" {
		return value
	}
	return "127.0.0.1:18080"
}
