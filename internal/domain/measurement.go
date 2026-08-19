package domain

import "math"

type Measurement struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
}

func (m Measurement) IsFinite() bool { return !math.IsNaN(m.Value) && !math.IsInf(m.Value, 0) }
func (m Measurement) InRange() bool  { return m.IsFinite() && m.Value >= m.Lower && m.Value <= m.Upper }
func (m Measurement) DistanceFromRange() float64 {
	if m.Value < m.Lower {
		return m.Lower - m.Value
	}
	if m.Value > m.Upper {
		return m.Value - m.Upper
	}
	return 0
}
func (m Measurement) Normalize() Measurement {
	span := m.Upper - m.Lower
	if span <= 0 || !m.IsFinite() {
		return m
	}
	m.Value = (m.Value - m.Lower) / span
	return m
}
func ClampMeasurement(m Measurement) Measurement {
	if m.Value < m.Lower {
		m.Value = m.Lower
	}
	if m.Value > m.Upper {
		m.Value = m.Upper
	}
	return m
}
func MeasurementNames(items []Measurement) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item.Name != "" {
			result = append(result, item.Name)
		}
	}
	return result
}
