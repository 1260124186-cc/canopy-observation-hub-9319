package validate

import (
	"example.com/canopy-observation-hub/internal/domain"
	"testing"
	"time"
)

func TestStationValidation(t *testing.T) {
	if err := Station(domain.Station{Code: "x", Name: "y", Latitude: 0, Longitude: 0, Capacity: 2}); err != nil {
		t.Fatal(err)
	}
	if err := Station(domain.Station{Code: "", Name: "y", Capacity: 2}); err == nil {
		t.Fatal("expected missing code error")
	}
}
func TestObservationValidation(t *testing.T) {
	o := domain.Observation{StationCode: "s", Species: "oak", Count: 1, ObservedAt: time.Now(), Observer: "a"}
	if err := Observation(o); err != nil {
		t.Fatal(err)
	}
}
