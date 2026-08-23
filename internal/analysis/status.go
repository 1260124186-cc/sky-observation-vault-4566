package analysis

import "example.com/skyobservationvault/internal/domain"

func IsActive(item domain.Observation) bool { return !IsClosed(item) }
func IsClosed(item domain.Observation) bool {
	return item.Status == domain.StatusAccepted || item.Status == domain.StatusRejected
}
func IsCapturing(item domain.Observation) bool { return item.Status == domain.StatusCapturing }
func IsQueued(item domain.Observation) bool    { return item.Status == domain.StatusQueued }
func IsReviewable(item domain.Observation) bool {
	return item.Status == domain.StatusReady || item.Status == domain.StatusCapturing || item.Status == domain.StatusQueued
}
func StatusGroup(item domain.Observation) string {
	switch {
	case IsClosed(item):
		return "closed"
	case IsReviewable(item):
		return "open"
	default:
		return "recovery"
	}
}
func CountStatus(items []domain.Observation, status domain.Status) int {
	n := 0
	for _, item := range items {
		if item.Status == status {
			n++
		}
	}
	return n
}
