package service

import (
	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/store"
	"testing"
	"time"
)

func TestObservationStoresCanonicalSpeciesName(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := NewStationService(stations).Register(domain.Station{Code: "ridge-12", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 10}); err != nil {
		t.Fatal(err)
	}
	observations := store.NewObservationRepository(memory)
	created, err := NewObservationService(stations, observations).Record(domain.Observation{StationCode: "ridge-12", Species: " Oak ", Count: 2, ObservedAt: time.Now(), Observer: "Mina"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Species != "oak" {
		t.Fatalf("species = %q, want oak", created.Species)
	}
	summary, err := NewSummaryService(stations, observations).Build("ridge-12", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.SpeciesCount != 1 || len(summary.Species) != 1 || summary.Species[0] != "oak" {
		t.Fatalf("summary species = %#v, want [oak]", summary.Species)
	}
}

// TestSpeciesNameEquivalence 验证大小写/首尾空格的等价写法录入后，
// 站点汇总按同一物种统计，数量与物种列表可信。
func TestSpeciesNameEquivalence(t *testing.T) {
	memory := &store.Memory{}
	stations := store.NewStationRepository(memory)
	if _, err := NewStationService(stations).Register(domain.Station{Code: "ridge-12", Name: "Ridge", Region: "north", Latitude: 1, Longitude: 1, Capacity: 10}); err != nil {
		t.Fatal(err)
	}
	observations := store.NewObservationRepository(memory)
	svc := NewObservationService(stations, observations)
	now := time.Now()
	for _, name := range []string{"Oak", " OAK ", "oak", "  oak  "} {
		if _, err := svc.Record(domain.Observation{StationCode: "ridge-12", Species: name, Count: 3, ObservedAt: now, Observer: "Mina"}); err != nil {
			t.Fatalf("record %q: %v", name, err)
		}
	}
	summary, err := NewSummaryService(stations, observations).Build("ridge-12", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.SpeciesCount != 1 || len(summary.Species) != 1 || summary.Species[0] != "oak" {
		t.Fatalf("species not merged into one: count=%d list=%#v", summary.SpeciesCount, summary.Species)
	}
	if summary.TotalIndividuals != 12 {
		t.Fatalf("total individuals = %d, want 12", summary.TotalIndividuals)
	}
}

// TestSpeciesNameIdempotent 验证已有标准格式的观测经归一化后不变。
func TestSpeciesNameIdempotent(t *testing.T) {
	cases := map[string]string{
		"oak":          "oak",
		"quercus robur": "quercus robur",
		"  oak  ":      "oak",
		"OAK":          "oak",
		"  Quercus Alba  ": "quercus alba",
	}
	for input, want := range cases {
		if got := domain.SpeciesName(input); got != want {
			t.Fatalf("SpeciesName(%q) = %q, want %q", input, got, want)
		}
		// 二次归一化结果不变，保证存量数据反复处理无副作用
		if got := domain.SpeciesName(want); got != want {
			t.Fatalf("re-normalizing %q = %q, want %q", want, got, want)
		}
	}
}
