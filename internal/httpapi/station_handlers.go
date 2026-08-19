package httpapi

import (
	"example.com/canopy-observation-hub/internal/domain"
	"net/http"
	"strings"
)

func (s *Server) listStations(w http.ResponseWriter, r *http.Request) {
	items := s.stations.List()
	page := ReadPage(r)
	WritePageHeaders(w, page, len(items))
	_, _ = PageWindow(page, len(items))
	writeJSON(w, http.StatusOK, map[string]any{"stations": SlicePage(items, page), "page_count": PageCount(len(items), page.Limit)})
}
func (s *Server) createStation(w http.ResponseWriter, r *http.Request) {
	var input domain.Station
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Region = strings.ToLower(strings.TrimSpace(input.Region))
	input.Status = domain.StationActive
	created, err := s.stations.Register(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
