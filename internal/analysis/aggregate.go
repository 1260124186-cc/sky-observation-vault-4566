package analysis

import "example.com/skyobservationvault/internal/domain"

func TotalRequested(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += item.RequestedFrames
	}
	return total
}
func TotalCaptured(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += len(item.Frames)
	}
	return total
}
func OverallRatio(items []domain.Observation) float64 {
	requested := TotalRequested(items)
	if requested == 0 {
		return 0
	}
	return float64(TotalCaptured(items)) / float64(requested)
}
func AnyActive(items []domain.Observation) bool {
	for _, item := range items {
		if item.Status != domain.StatusAccepted && item.Status != domain.StatusRejected {
			return true
		}
	}
	return false
}
func AllClosed(items []domain.Observation) bool { return len(items) > 0 && !AnyActive(items) }
func Targets(items []domain.Observation) map[string]int {
	out := map[string]int{}
	for _, item := range items {
		out[item.Target]++
	}
	return out
}
func Observers(items []domain.Observation) map[string]int {
	out := map[string]int{}
	for _, item := range items {
		out[item.Observer]++
	}
	return out
}
