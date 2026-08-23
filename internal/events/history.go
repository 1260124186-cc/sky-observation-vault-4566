package events

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
	"time"
)

func Ordered(history []domain.Event) []domain.Event {
	sort.SliceStable(history, func(i, j int) bool { return history[i].At.Before(history[j].At) })
	return history
}
func Last(history []domain.Event) domain.Event {
	if len(history) == 0 {
		return domain.Event{}
	}
	return history[len(history)-1]
}
func Since(history []domain.Event, at time.Time) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range history {
		if !event.At.Before(at) {
			out = append(out, event)
		}
	}
	return out
}
