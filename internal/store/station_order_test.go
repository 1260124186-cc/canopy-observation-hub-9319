package store

import (
	"example.com/canopy-observation-hub/internal/domain"
	"strings"
	"testing"
)

func TestListStationsUsesAscendingStationCode(t *testing.T) {
	repository := NewStationRepository(&Memory{})
	for _, code := range []string{"ridge-10", "alpine-10", "marsh-10"} {
		if _, err := repository.CreateStation(domain.Station{Code: code, Name: code, Capacity: 1}); err != nil {
			t.Fatal(err)
		}
	}
	items := repository.ListStations()
	codes := make([]string, 0, len(items))
	for _, item := range items {
		codes = append(codes, item.Code)
	}
	if got := strings.Join(codes, ", "); got != "alpine-10, marsh-10, ridge-10" {
		t.Fatalf("station order = %s, want alpine-10, marsh-10, ridge-10", got)
	}
}
