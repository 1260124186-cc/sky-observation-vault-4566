package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"time"
)

func CreatedBefore(item domain.Observation, cutoff time.Time) bool {
	return item.CreatedAt.Before(cutoff)
}
func UpdatedAfter(item domain.Observation, start time.Time) bool { return item.UpdatedAt.After(start) }
func EventAfter(item domain.Observation, start time.Time) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range item.Events {
		if event.At.After(start) {
			out = append(out, event)
		}
	}
	return out
}
func FrameAfter(item domain.Observation, start time.Time) []domain.Frame {
	out := make([]domain.Frame, 0)
	for _, frame := range item.Frames {
		if frame.CapturedAt.After(start) {
			out = append(out, frame)
		}
	}
	return out
}
func Age(item domain.Observation, now time.Time) time.Duration { return now.Sub(item.CreatedAt) }
func Fresh(item domain.Observation, now time.Time, max time.Duration) bool {
	return Age(item, now) <= max
}
func LatestEventAt(item domain.Observation) time.Time {
	if len(item.Events) == 0 {
		return time.Time{}
	}
	latest := item.Events[0].At
	for _, event := range item.Events[1:] {
		if event.At.After(latest) {
			latest = event.At
		}
	}
	return latest
}
