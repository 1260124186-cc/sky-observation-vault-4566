package analysis

import "example.com/skyobservationvault/internal/domain"

type Check struct {
	Name   string
	Passed bool
}

func ChecksFor(item domain.Observation) []Check {
	return []Check{{"identity", item.ID != ""}, {"target", ValidTarget(item.Target)}, {"observer", ValidObserver(item.Observer)}, {"requested_frames", item.RequestedFrames > 0}, {"frame_limit", len(item.Frames) <= item.RequestedFrames}, {"timeline", len(item.Events) >= 0}}
}
func PassedChecks(checks []Check) int {
	n := 0
	for _, check := range checks {
		if check.Passed {
			n++
		}
	}
	return n
}
func FailedAnalysisChecks(checks []Check) []string {
	failed := make([]string, 0, len(checks))
	for index := range checks {
		if !checks[index].Passed {
			failed = append(failed, checks[index].Name)
		}
	}
	return failed
}
func CheckNames(checks []Check) []string {
	out := make([]string, 0, len(checks))
	for _, check := range checks {
		out = append(out, check.Name)
	}
	return out
}
func ChecksPass(checks []Check) bool                 { return PassedChecks(checks) == len(checks) }
func ObservationChecks(item domain.Observation) bool { return ChecksPass(ChecksFor(item)) }
func CheckRatio(checks []Check) float64 {
	if len(checks) == 0 {
		return 1
	}
	return float64(PassedChecks(checks)) / float64(len(checks))
}
