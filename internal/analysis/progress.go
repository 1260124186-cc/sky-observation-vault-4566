package analysis

import "example.com/skyobservationvault/internal/domain"

func Ratio(item domain.Observation) float64 {
	if item.RequestedFrames <= 0 {
		return 0
	}
	ratio := float64(len(item.Frames)) / float64(item.RequestedFrames)
	if ratio > 1 {
		return 1
	}
	return ratio
}
func Percent(item domain.Observation) int { return int(Ratio(item) * 100) }
func Remaining(item domain.Observation) int {
	n := item.RequestedFrames - len(item.Frames)
	if n < 0 {
		return 0
	}
	return n
}
func ProgressBand(item domain.Observation) string {
	p := Percent(item)
	switch {
	case p == 0:
		return "empty"
	case p < 100:
		return "partial"
	default:
		return "complete"
	}
}
func CanFinish(item domain.Observation) bool {
	return Remaining(item) == 0 && item.Status == domain.StatusReady
}
func WorkLeft(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += Remaining(item)
	}
	return total
}
func CompleteCount(items []domain.Observation) int {
	n := 0
	for _, item := range items {
		if Remaining(item) == 0 {
			n++
		}
	}
	return n
}
