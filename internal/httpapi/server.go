package httpapi

import (
	"example.com/canopy-observation-hub/internal/service"
	"net/http"
)

type Server struct {
	stations     *service.StationService
	observations *service.ObservationService
	samples      *service.SampleService
	summary      *service.SummaryService
	insights     *service.InsightService
}

func NewServer(stations *service.StationService, observations *service.ObservationService, samples *service.SampleService, summary *service.SummaryService, insights *service.InsightService) *Server {
	return &Server{stations: stations, observations: observations, samples: samples, summary: summary, insights: insights}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	return logging(recovering(mux))
}
