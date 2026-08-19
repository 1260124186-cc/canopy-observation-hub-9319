package validate

import (
	"example.com/canopy-observation-hub/internal/domain"
	"fmt"
)

func Measurement(m domain.Measurement) error {
	if domain.NormalizeMeasurementName(m.Name) == "" {
		return fmt.Errorf("measurement name is required")
	}
	if m.Unit == "" {
		return fmt.Errorf("measurement unit is required")
	}
	if !m.IsFinite() {
		return fmt.Errorf("measurement value must be finite")
	}
	if m.Upper <= m.Lower {
		return fmt.Errorf("measurement range is invalid")
	}
	return nil
}
func Measurements(items []domain.Measurement) error {
	if len(items) > 32 {
		return fmt.Errorf("too many measurements")
	}
	// 用归一化后的名称识别重复项，使 "pH" 与 " ph " 视为同一指标。
	names := map[string]bool{}
	for _, item := range items {
		if err := Measurement(item); err != nil {
			return err
		}
		normal := domain.NormalizeMeasurementName(item.Name)
		if names[normal] {
			return fmt.Errorf("duplicate measurement %q", normal)
		}
		names[normal] = true
	}
	return nil
}
func Integrity(score float64) error {
	if score < 0 || score > 1 {
		return fmt.Errorf("integrity must be between zero and one")
	}
	return nil
}
func Temperature(value float64) error {
	if value < -80 || value > 80 {
		return fmt.Errorf("temperature outside sensor range")
	}
	return nil
}
func QualityPair(score, temperature float64) error {
	if err := Integrity(score); err != nil {
		return err
	}
	return Temperature(temperature)
}
