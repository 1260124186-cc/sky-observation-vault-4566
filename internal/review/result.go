package review

import (
	"example.com/skyobservationvault/internal/domain"
	"fmt"
)

type Result struct {
	Decision string
	Final    bool
	Message  string
}

func BuildResult(item domain.Observation) Result {
	final := item.Status == domain.StatusAccepted || item.Status == domain.StatusRejected
	return Result{Decision: decisionOf(item), Final: final, Message: fmt.Sprintf("%s has status %s", item.ID, item.Status)}
}
func decisionOf(item domain.Observation) string {
	if item.Review == nil {
		return "pending"
	}
	return item.Review.Decision
}
func ReviewSummary(item domain.Observation) string {
	result := BuildResult(item)
	return result.Message
}
func CanAccept(item domain.Observation) bool {
	return len(item.Frames) >= item.RequestedFrames && item.Status == domain.StatusReady
}
