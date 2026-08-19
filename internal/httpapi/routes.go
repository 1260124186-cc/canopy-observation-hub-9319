package httpapi

import "net/http"

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /v1/stations", s.listStations)
	mux.HandleFunc("POST /v1/stations", s.createStation)
	mux.HandleFunc("GET /v1/observations", s.listObservations)
	mux.HandleFunc("POST /v1/observations", s.createObservation)
	mux.HandleFunc("PATCH /v1/observations/{id}/review", s.reviewObservation)
	mux.HandleFunc("POST /v1/samples", s.createSample)
	mux.HandleFunc("GET /v1/samples/{id}", s.getSample)
	mux.HandleFunc("GET /v1/summary", s.summaryReport)
	mux.HandleFunc("GET /v1/alerts", s.listAlerts)
	mux.HandleFunc("GET /v1/insights", s.insightsReport)
	mux.HandleFunc("POST /v1/notes", s.createNote)
	mux.HandleFunc("GET /v1/notes", s.listNotes)
	mux.HandleFunc("PATCH /v1/notes/{id}/publish", s.publishNote)
	mux.HandleFunc("PATCH /v1/notes/{id}/archive", s.archiveNote)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "canopy-observation-hub"})
}
