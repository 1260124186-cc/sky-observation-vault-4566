package ingest

import "example.com/skyobservationvault/internal/domain"

type CaptureCheck struct {
	Name  string
	Valid bool
}

func Checks(frame domain.Frame) []CaptureCheck {
	return []CaptureCheck{{"exposure", frame.ExposureMS > 0}, {"filter", frame.Filter != ""}, {"checksum", frame.Checksum != ""}}
}
func AllPassed(checks []CaptureCheck) bool {
	for _, check := range checks {
		if !check.Valid {
			return false
		}
	}
	return true
}
func FailedNames(checks []CaptureCheck) []string {
	out := make([]string, 0)
	for _, check := range checks {
		if !check.Valid {
			out = append(out, check.Name)
		}
	}
	return out
}
func CaptureCount(item domain.Observation) int { return len(item.Frames) }
