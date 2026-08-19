package httpapi

import (
	"example.com/canopy-observation-hub/internal/domain"
	"net/http"
	"strings"
)

func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	station := r.URL.Query().Get("station_code")
	items := s.observations.List(station)
	page := ReadPage(r)
	WritePageHeaders(w, page, len(items))
	writeJSON(w, http.StatusOK, map[string]any{"observations": SlicePage(items, page), "page_count": PageCount(len(items), page.Limit)})
}
func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	var input domain.Observation
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Species = domain.SpeciesName(input.Species)
	input.Observer = strings.TrimSpace(input.Observer)
	input.Status = domain.ObservationPending
	created, err := s.observations.Record(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
func (s *Server) reviewObservation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Status   domain.ObservationStatus `json:"status"`
		Reviewer string                   `json:"reviewer"`
		Note     string                   `json:"note"`
	}
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.observations.Review(r.PathValue("id"), input.Status, strings.TrimSpace(input.Reviewer), input.Note)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("X-Review-State", updated.ReviewStatus())
	writeJSON(w, http.StatusOK, updated)
}
