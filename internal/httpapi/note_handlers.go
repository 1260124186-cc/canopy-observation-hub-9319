package httpapi

import (
	"net/http"
	"time"

	"example.com/canopy-observation-hub/internal/validate"
)

func (s *Server) createNote(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StationCode string    `json:"station_code"`
		Author      string    `json:"author"`
		Text        string    `json:"text"`
		Tags        []string  `json:"tags"`
		RecordedAt  time.Time `json:"recorded_at"`
	}
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	note, err := s.insights.AddNote(input.StationCode, input.Author, input.Text, input.Tags, input.RecordedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

func (s *Server) listNotes(w http.ResponseWriter, r *http.Request) {
	window, err := validate.ParseDateWindow(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	notes := s.insights.ListNotes(r.URL.Query().Get("station_code"), window.From, window.To)
	total := len(notes)
	page := ReadPage(r)
	WritePageHeaders(w, page, total)
	start, end := PageWindow(page, total)
	notes = notes[start:end]
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes, "page_count": PageCount(total, page.Limit)})
}

func (s *Server) publishNote(w http.ResponseWriter, r *http.Request) {
	note, err := s.insights.PublishNote(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if !note.IsPublic() {
		writeError(w, http.StatusConflict, "note could not be published")
		return
	}
	w.Header().Set("X-Note-Visibility", note.Visibility)
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) archiveNote(w http.ResponseWriter, r *http.Request) {
	note, err := s.insights.ArchiveNote(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if note.Visibility != "archived" {
		writeError(w, http.StatusConflict, "note could not be archived")
		return
	}
	w.Header().Set("X-Note-Visibility", "archived")
	writeJSON(w, http.StatusOK, note)
}
