package httpapi

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestWriteServiceErrorMapsMissingResource(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeServiceError(recorder, errors.New("observation \"missing\" not found"))
	if recorder.Code != 404 {
		t.Fatalf("expected not found status, got %d", recorder.Code)
	}
}
