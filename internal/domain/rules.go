package domain

import "time"

type RuleResult struct {
	Name    string
	Passed  bool
	Message string
}

func ValidateLifecycle(item Observation) []RuleResult {
	return []RuleResult{
		{Name: "has_id", Passed: item.ID != "", Message: "observation id is present"},
		{Name: "has_target", Passed: item.Target != "", Message: "target is present"},
		{Name: "frame_limit", Passed: len(item.Frames) <= item.RequestedFrames, Message: "captured frames do not exceed request"},
		{Name: "timestamps", Passed: !item.CreatedAt.IsZero() && !item.UpdatedAt.IsZero(), Message: "timestamps are populated"},
	}
}
func LatestUpdate(item Observation) time.Time { return item.UpdatedAt }
func TimelineLength(item Observation) int     { return len(item.Events) + len(item.Frames) }
func StatusRank(status Status) int {
	ranks := map[Status]int{StatusQueued: 1, StatusCapturing: 2, StatusReady: 3, StatusNeedsCapture: 2, StatusAccepted: 4, StatusRejected: 4}
	return ranks[status]
}
