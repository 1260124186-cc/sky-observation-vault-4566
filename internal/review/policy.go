package review

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func Allowed(decision string) bool {
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case "accept", "reject", "request_capture":
		return true
	}
	return false
}
func NeedsMoreCapture(item domain.Observation) bool { return item.Status == domain.StatusNeedsCapture }
func DecisionLabel(decision string) string {
	switch decision {
	case "accept":
		return "accepted"
	case "reject":
		return "rejected"
	case "request_capture":
		return "capture_requested"
	}
	return "unknown"
}
