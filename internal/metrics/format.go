package metrics

import "fmt"

func Label(s Summary) string {
	return fmt.Sprintf("%s: %d observations, %d species, %d pending", s.StationCode, s.ObservationCount, s.SpeciesCount, s.PendingCount)
}
