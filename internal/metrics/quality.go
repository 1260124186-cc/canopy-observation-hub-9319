package metrics

import "example.com/canopy-observation-hub/internal/domain"

type QualitySummary struct {
	Accepted  int     `json:"accepted"`
	Review    int     `json:"review"`
	Rejected  int     `json:"rejected"`
	MeanScore float64 `json:"mean_score"`
	MinScore  float64 `json:"min_score"`
	MaxScore  float64 `json:"max_score"`
}

func BuildQualitySummary(items []domain.Sample) QualitySummary {
	result := QualitySummary{MinScore: 1}
	if len(items) == 0 {
		result.MinScore = 0
		return result
	}
	total := 0.0
	for _, item := range items {
		score := item.QualityScore()
		total += score
		if score < result.MinScore {
			result.MinScore = score
		}
		if score > result.MaxScore {
			result.MaxScore = score
		}
		switch item.Status {
		case domain.SampleAccepted:
			result.Accepted++
		case domain.SampleReview:
			result.Review++
		case domain.SampleRejected:
			result.Rejected++
		}
	}
	result.MeanScore = total / float64(len(items))
	return result
}
func QualityLabel(summary QualitySummary) string {
	switch {
	case summary.Rejected > 0:
		return "attention"
	case summary.Review > 0:
		return "review"
	default:
		return "clear"
	}
}
func IsQualityImproving(previous, current QualitySummary) bool {
	return current.MeanScore > previous.MeanScore
}
