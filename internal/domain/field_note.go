package domain

import "time"

type FieldNote struct {
	ID          string    `json:"id"`
	StationCode string    `json:"station_code"`
	Author      string    `json:"author"`
	Text        string    `json:"text"`
	Tags        []string  `json:"tags"`
	RecordedAt  time.Time `json:"recorded_at"`
	Visibility  string    `json:"visibility"`
}

func (n FieldNote) IsPublic() bool { return n.Visibility == "public" }
func (n FieldNote) HasTag(tag string) bool {
	for _, item := range n.Tags {
		if item == tag {
			return true
		}
	}
	return false
}
func (n FieldNote) WithTag(tag string) FieldNote {
	if !n.HasTag(tag) {
		n.Tags = append(n.Tags, tag)
	}
	return n
}
func (n FieldNote) WithoutTag(tag string) FieldNote {
	filtered := make([]string, 0, len(n.Tags))
	for _, item := range n.Tags {
		if item != tag {
			filtered = append(filtered, item)
		}
	}
	n.Tags = filtered
	return n
}
func (n FieldNote) Summary() string {
	if len(n.Text) <= 80 {
		return n.Text
	}
	return n.Text[:80] + "…"
}
func NewFieldNote(station, author, text string, at time.Time) FieldNote {
	return FieldNote{StationCode: station, Author: author, Text: text, RecordedAt: at, Visibility: "private"}
}
func PublishNote(n FieldNote) FieldNote { n.Visibility = "public"; return n }
func ArchiveNote(n FieldNote) FieldNote { n.Visibility = "archived"; return n }
