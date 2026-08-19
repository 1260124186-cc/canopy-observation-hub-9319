package metrics

import (
	"example.com/canopy-observation-hub/internal/domain"
	"sort"
	"time"
)

type DailyObservation struct {
	Day              string   `json:"day"`
	ObservationCount int      `json:"observation_count"`
	Individuals      int      `json:"individuals"`
	Species          []string `json:"species"`
	Reviewed         int      `json:"reviewed"`
	Pending          int      `json:"pending"`
}

type Coverage struct {
	DaysObserved      int     `json:"days_observed"`
	FirstDay          string  `json:"first_day,omitempty"`
	LastDay           string  `json:"last_day,omitempty"`
	AveragePerDay     float64 `json:"average_per_day"`
	Consistency       string  `json:"consistency"`
	LatestObservation string  `json:"latest_observation,omitempty"`
}

func BuildDailyTimeline(items []domain.Observation) []DailyObservation {
	groups := map[string]*DailyObservation{}
	speciesByDay := map[string]map[string]bool{}
	for _, item := range items {
		day := item.ObservedAt.UTC().Format("2006-01-02")
		group := groups[day]
		if group == nil {
			group = &DailyObservation{Day: day}
			groups[day] = group
			speciesByDay[day] = map[string]bool{}
		}
		group.ObservationCount++
		group.Individuals += item.Count
		if item.IsReviewed() {
			group.Reviewed++
		} else {
			group.Pending++
		}
		speciesByDay[day][item.Species] = true
	}
	result := make([]DailyObservation, 0, len(groups))
	for day, group := range groups {
		for species := range speciesByDay[day] {
			group.Species = append(group.Species, species)
		}
		sort.Strings(group.Species)
		result = append(result, *group)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Day < result[j].Day })
	return result
}

func BuildCoverage(items []domain.Observation) Coverage {
	timeline := BuildDailyTimeline(items)
	result := Coverage{DaysObserved: len(timeline), Consistency: "none"}
	if len(timeline) == 0 {
		return result
	}
	result.FirstDay = timeline[0].Day
	result.LastDay = timeline[len(timeline)-1].Day
	result.LatestObservation = result.LastDay
	total := 0
	for _, day := range timeline {
		total += day.ObservationCount
	}
	result.AveragePerDay = float64(total) / float64(len(timeline))
	if len(timeline) == 1 {
		result.Consistency = "single-day"
		return result
	}
	gaps := 0
	for index := 1; index < len(timeline); index++ {
		previous, _ := time.Parse("2006-01-02", timeline[index-1].Day)
		current, _ := time.Parse("2006-01-02", timeline[index].Day)
		if current.Sub(previous) > 48*time.Hour {
			gaps++
		}
	}
	switch {
	case gaps == 0:
		result.Consistency = "continuous"
	case gaps <= len(timeline)/2:
		result.Consistency = "intermittent"
	default:
		result.Consistency = "sparse"
	}
	return result
}

func TrendDirection(timeline []DailyObservation) string {
	if len(timeline) < 2 {
		return "stable"
	}
	midpoint := len(timeline) / 2
	first, second := 0, 0
	for index, day := range timeline {
		if index < midpoint {
			first += day.Individuals
		} else {
			second += day.Individuals
		}
	}
	if second > first*11/10 {
		return "rising"
	}
	if second*10 < first*9 {
		return "falling"
	}
	return "stable"
}

func QualityBand(score float64) string {
	switch {
	case score >= 0.9:
		return "excellent"
	case score >= 0.8:
		return "good"
	case score >= 0.45:
		return "review"
	default:
		return "poor"
	}
}

func QualityAdvice(summary QualitySummary) []string {
	advice := make([]string, 0, 4)
	if summary.Rejected > 0 {
		advice = append(advice, "isolate rejected samples before analysis")
	}
	if summary.Review > 0 {
		advice = append(advice, "complete manual quality review")
	}
	if summary.MeanScore < 0.8 && summary.Accepted > 0 {
		advice = append(advice, "inspect collection temperature and integrity")
	}
	if len(advice) == 0 {
		advice = append(advice, "quality checks are clear")
	}
	return advice
}

func SpeciesDiversity(items []domain.Observation) float64 {
	if len(items) == 0 {
		return 0
	}
	seen := map[string]bool{}
	for _, item := range items {
		seen[item.Species] = true
	}
	return float64(len(seen)) / float64(len(items))
}
