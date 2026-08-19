package domain

import (
	"testing"
	"time"
)

func TestSampleEvaluate(t *testing.T) {
	accepted := (Sample{TemperatureC: 4, IntegrityScore: .95}).Evaluate()
	if accepted.Status != SampleAccepted {
		t.Fatalf("want accepted, got %s", accepted.Status)
	}
	review := (Sample{TemperatureC: 12, IntegrityScore: .8}).Evaluate()
	if review.Status != SampleReview {
		t.Fatalf("want review, got %s", review.Status)
	}
}
func TestObservationReview(t *testing.T) {
	o := Observation{Status: ObservationPending}
	updated := o.Review(ObservationApproved, "r", "ok", time.Now())
	if !updated.IsReviewed() {
		t.Fatal("review not applied")
	}
}
