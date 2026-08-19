package httpapi

import "testing"

func TestSlicePageIncludesRequestedLimit(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	page := SlicePage(items, PageFromValues(1, 2))
	if len(page) != 2 || page[0] != "b" || page[1] != "c" {
		t.Fatalf("unexpected page: %#v", page)
	}
}
