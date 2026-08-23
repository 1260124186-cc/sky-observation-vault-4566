package domain

import (
	"fmt"
	"strings"
)

func StatusText(status Status) string {
	switch status {
	case StatusQueued:
		return "queued"
	case StatusCapturing:
		return "capturing"
	case StatusReady:
		return "ready_for_review"
	case StatusAccepted:
		return "accepted"
	case StatusRejected:
		return "rejected"
	case StatusNeedsCapture:
		return "needs_capture"
	default:
		return "unknown"
	}
}
func NormalizeTarget(target string) string { return strings.Join(strings.Fields(target), " ") }
func ObservationLabel(item Observation) string {
	return fmt.Sprintf("%s:%s", item.ID, NormalizeTarget(item.Target))
}
func EventKinds(item Observation) []string {
	out := make([]string, 0, len(item.Events))
	for _, event := range item.Events {
		out = append(out, event.Kind)
	}
	return out
}
func HasDecision(item Observation) bool { return item.Review != nil && item.Review.Decision != "" }
