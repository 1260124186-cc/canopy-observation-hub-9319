package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sort"
	"sync"
	"time"
)

type NoteRepository struct {
	mu     sync.RWMutex
	items  map[string]domain.FieldNote
	memory *Memory
}

func NewNoteRepository(memory *Memory) *NoteRepository {
	return &NoteRepository{items: map[string]domain.FieldNote{}, memory: memory}
}
func (r *NoteRepository) Add(note domain.FieldNote) domain.FieldNote {
	r.mu.Lock()
	defer r.mu.Unlock()
	note.ID = r.memory.NextID("note")
	r.items[note.ID] = note
	return note
}
func (r *NoteRepository) Find(id string) (domain.FieldNote, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	note, ok := r.items[id]
	return note, ok
}
func (r *NoteRepository) List(station string, from, to time.Time) []domain.FieldNote {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.FieldNote, 0)
	for _, note := range r.items {
		if station != "" && note.StationCode != station {
			continue
		}
		if !from.IsZero() && note.RecordedAt.Before(from) {
			continue
		}
		if !to.IsZero() && !note.RecordedAt.Before(to) {
			continue
		}
		result = append(result, note)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RecordedAt.Before(result[j].RecordedAt) })
	return result
}
func (r *NoteRepository) Replace(note domain.FieldNote) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[note.ID]; !ok {
		return false
	}
	r.items[note.ID] = note
	return true
}
func (r *NoteRepository) Count(station string) int {
	return len(r.List(station, time.Time{}, time.Time{}))
}
