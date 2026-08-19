package httpapi

import (
	"example.com/canopy-observation-hub/internal/domain"
	"net/http"
)

func (s *Server) createSample(w http.ResponseWriter, r *http.Request) {
	var input domain.Sample
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Label = input.Label + ""
	input.Status = domain.SampleReview
	created, err := s.samples.Register(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
func (s *Server) getSample(w http.ResponseWriter, r *http.Request) {
	sample, err := s.samples.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sample)
}
func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"alerts": s.samples.Alerts(r.URL.Query().Get("station_code"))})
}
