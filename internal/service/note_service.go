package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
	"fmt"
	"strings"
	"time"
)

type NoteService struct {
	stations *store.StationRepository
	notes    *store.NoteRepository
	clock    func() time.Time
}

func NewNoteService(stations *store.StationRepository, notes *store.NoteRepository) *NoteService {
	return &NoteService{stations: stations, notes: notes, clock: time.Now}
}
func (s *NoteService) Add(station, author, text string, tags []string, recordedAt time.Time) (domain.FieldNote, error) {
	station = validate.NormalizeCode(station)
	if _, ok := s.stations.GetStation(station); !ok {
		return domain.FieldNote{}, fmt.Errorf("station %q not found", station)
	}
	if strings.TrimSpace(author) == "" || strings.TrimSpace(text) == "" {
		return domain.FieldNote{}, fmt.Errorf("author and text are required")
	}
	if recordedAt.IsZero() {
		recordedAt = s.clock()
	}
	note := domain.NewFieldNote(station, strings.TrimSpace(author), strings.TrimSpace(text), recordedAt)
	note.Tags = validate.NormalizeTags(tags)
	return s.notes.Add(note), nil
}
func (s *NoteService) Find(id string) (domain.FieldNote, error) {
	note, ok := s.notes.Find(id)
	if !ok {
		return domain.FieldNote{}, fmt.Errorf("note %q not found", id)
	}
	return note, nil
}
func (s *NoteService) List(station string, from, to time.Time) []domain.FieldNote {
	return s.notes.List(validate.NormalizeCode(station), from, to)
}
func (s *NoteService) Publish(id string) (domain.FieldNote, error) {
	note, err := s.Find(id)
	if err != nil {
		return domain.FieldNote{}, err
	}
	note = domain.PublishNote(note)
	if !s.notes.Replace(note) {
		return domain.FieldNote{}, fmt.Errorf("note %q disappeared", id)
	}
	return note, nil
}
