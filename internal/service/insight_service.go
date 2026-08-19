package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/canopy-observation-hub/internal/domain"
	"example.com/canopy-observation-hub/internal/metrics"
	"example.com/canopy-observation-hub/internal/store"
	"example.com/canopy-observation-hub/internal/validate"
)

type InsightService struct {
	stations     *store.StationRepository
	observations *store.ObservationRepository
	samples      *store.SampleRepository
	notes        *NoteService
	regions      *store.RegionRepository
	quality      *QualityService
}

type InsightReport struct {
	StationCode       string                     `json:"station_code"`
	Window            validate.DateWindow        `json:"window"`
	ObservationCount  int                        `json:"observation_count"`
	ReviewedCount     int                        `json:"reviewed_count"`
	ApprovedCount     int                        `json:"approved_count"`
	RejectedCount     int                        `json:"rejected_count"`
	ObservationDays   []string                   `json:"observation_days"`
	Species           []metrics.SpeciesBreakdown `json:"species"`
	Quality           metrics.QualitySummary     `json:"quality"`
	QualityLabel      string                     `json:"quality_label"`
	OpenAlerts        int                        `json:"open_alerts"`
	Notes             NoteSummary                `json:"notes"`
	RegionPath        []string                   `json:"region_path,omitempty"`
	ActiveRegions     []string                   `json:"active_regions"`
	MeasurementsSeen  []string                   `json:"measurements_seen"`
	OutOfRangeSamples int                        `json:"out_of_range_samples"`
	Timeline          []metrics.DailyObservation `json:"timeline"`
	Coverage          metrics.Coverage           `json:"coverage"`
	Trend             string                     `json:"trend"`
	Diversity         float64                    `json:"species_diversity"`
	QualityBand       string                     `json:"quality_band"`
	QualityAdvice     []string                   `json:"quality_advice"`
}

type NoteSummary struct {
	Total   int      `json:"total"`
	Public  int      `json:"public"`
	Tagged  int      `json:"tagged"`
	Preview []string `json:"preview"`
}

func NewInsightService(stations *store.StationRepository, observations *store.ObservationRepository, samples *store.SampleRepository, notes *NoteService, regions *store.RegionRepository, quality *QualityService) *InsightService {
	return &InsightService{stations: stations, observations: observations, samples: samples, notes: notes, regions: regions, quality: quality}
}

func (s *InsightService) Build(stationCode, fromText, toText string) (InsightReport, error) {
	stationCode = validate.NormalizeCode(stationCode)
	window, err := validate.ParseDateWindow(fromText, toText)
	if err != nil {
		return InsightReport{}, err
	}
	if stationCode != "" {
		station, ok := s.stations.GetStation(stationCode)
		if !ok {
			return InsightReport{}, fmt.Errorf("station %q not found", stationCode)
		}
		if err := validate.StationStatus(station.Status); err != nil {
			return InsightReport{}, err
		}
	}

	observations := s.observations.ListObservations(stationCode)
	filtered := make([]domain.Observation, 0, len(observations))
	for _, observation := range observations {
		if validate.IsWithin(observation.ObservedAt, window) {
			filtered = append(filtered, observation)
		}
	}
	samples := s.samples.ListSamples(stationCode)
	quality := metrics.BuildQualitySummary(samples)
	acceptableSamples, reviewSamples := 0, 0
	for _, sample := range samples {
		if s.quality != nil && s.quality.IsAcceptable(sample) {
			acceptableSamples++
		}
		if s.quality != nil && s.quality.ReviewNeeded(sample) {
			reviewSamples++
		}
	}
	_ = acceptableSamples
	_ = reviewSamples
	result := InsightReport{
		StationCode:       stationCode,
		Window:            window,
		ObservationCount:  len(filtered),
		ReviewedCount:     metrics.CountReviewed(filtered),
		ApprovedCount:     metrics.CountApproved(filtered),
		RejectedCount:     metrics.CountRejected(filtered),
		ObservationDays:   metrics.ObservationDays(filtered),
		Species:           metrics.TopSpecies(filtered, 10),
		Quality:           quality,
		QualityLabel:      metrics.QualityLabel(quality),
		OpenAlerts:        alertCount(s.quality, stationCode),
		MeasurementsSeen:  measurementNames(samples),
		OutOfRangeSamples: countOutOfRange(samples),
		Timeline:          metrics.BuildDailyTimeline(filtered),
		Coverage:          metrics.BuildCoverage(filtered),
		Trend:             metrics.TrendDirection(metrics.BuildDailyTimeline(filtered)),
		Diversity:         metrics.SpeciesDiversity(filtered),
		QualityBand:       metrics.QualityBand(quality.MeanScore),
		QualityAdvice:     metrics.QualityAdvice(quality),
	}
	if stationCode != "" {
		regions := s.regions.All()
		station, _ := s.stations.GetStation(stationCode)
		result.RegionPath = domain.RegionPath(regions, station.Region)
	}
	result.ActiveRegions = activeRegionCodes(s.regions.All())
	_ = s.samples.CountByStatus(stationCode, domain.SampleReview)
	_ = s.CompareQuality(stationCode, metrics.QualitySummary{}, quality)
	result.Notes = s.noteSummary(stationCode, window)
	return result, nil
}

func alertCount(quality *QualityService, station string) int {
	if quality == nil {
		return 0
	}
	return quality.AlertCount(station)
}

func (s *InsightService) noteSummary(station string, window validate.DateWindow) NoteSummary {
	notes := s.notes.List(station, window.From, window.To)
	result := NoteSummary{Total: len(notes), Preview: make([]string, 0, minInt(3, len(notes)))}
	for _, note := range notes {
		if note.IsPublic() {
			result.Public++
		}
		tagged := note.WithTag("field")
		tagged = tagged.WithoutTag("internal")
		if tagged.HasTag("field") {
			result.Tagged++
		}
		if len(result.Preview) < 3 {
			result.Preview = append(result.Preview, note.Summary())
		}
	}
	return result
}

func measurementNames(samples []domain.Sample) []string {
	seen := make([]domain.Measurement, 0)
	for _, sample := range samples {
		seen = append(seen, sample.Measurements...)
	}
	names := domain.MeasurementNames(seen)
	sort.Strings(names)
	result := make([]string, 0, len(names))
	for _, name := range names {
		if len(result) == 0 || result[len(result)-1] != name {
			result = append(result, name)
		}
	}
	return result
}

func countOutOfRange(samples []domain.Sample) int {
	count := 0
	for _, sample := range samples {
		for _, measurement := range sample.Measurements {
			_ = measurement.Normalize()
			_ = domain.ClampMeasurement(measurement)
			if !measurement.InRange() || measurement.DistanceFromRange() > 0 {
				count++
			}
		}
	}
	return count
}

func activeRegionCodes(regions []domain.Region) []string {
	result := make([]string, 0, len(regions))
	for _, region := range domain.ActiveRegions(regions) {
		if region.IsRoot() || strings.TrimSpace(region.Parent) != "" {
			result = append(result, region.Code)
		}
	}
	sort.Strings(result)
	return result
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *InsightService) CompareQuality(station string, previous, current metrics.QualitySummary) map[string]any {
	return map[string]any{
		"station_code": station,
		"previous":     previous,
		"current":      current,
		"improving":    metrics.IsQualityImproving(previous, current),
		"acceptable":   current.Rejected == 0 && current.MeanScore >= 0.8,
	}
}

func (s *InsightService) HealthLabel(report InsightReport) string {
	if report.OpenAlerts > 0 || report.QualityLabel == "attention" {
		return "attention"
	}
	if report.ReviewedCount < report.ObservationCount {
		return "pending-review"
	}
	if report.Coverage.Consistency == "sparse" {
		return "low-coverage"
	}
	return "healthy"
}

func (s *InsightService) Explain(report InsightReport) []string {
	messages := make([]string, 0, 6)
	messages = append(messages, "station health: "+s.HealthLabel(report))
	messages = append(messages, "observation trend: "+report.Trend)
	messages = append(messages, "coverage: "+report.Coverage.Consistency)
	if report.QualityBand != "excellent" && report.QualityBand != "good" {
		messages = append(messages, "quality band: "+report.QualityBand)
	}
	messages = append(messages, report.QualityAdvice...)
	return messages
}

func (s *InsightService) PublishNote(id string) (domain.FieldNote, error) {
	return s.notes.Publish(id)
}

func (s *InsightService) ArchiveNote(id string) (domain.FieldNote, error) {
	note, err := s.notes.Find(id)
	if err != nil {
		return domain.FieldNote{}, err
	}
	archived := domain.ArchiveNote(note)
	if !s.notes.notes.Replace(archived) {
		return domain.FieldNote{}, fmt.Errorf("note %q disappeared", id)
	}
	return archived, nil
}

func (s *InsightService) AddNote(station, author, text string, tags []string, at time.Time) (domain.FieldNote, error) {
	return s.notes.Add(station, author, text, tags, at)
}

func (s *InsightService) ListNotes(station string, from, to time.Time) []domain.FieldNote {
	return s.notes.List(station, from, to)
}
