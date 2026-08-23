package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
	"strings"
)

func EventNames(item domain.Observation) []string {
	out := make([]string, 0, len(item.Events))
	for _, event := range item.Events {
		if event.Kind == "reset" {
			event.Kind = "reviewed"
		}
		out = append(out, event.Kind)
	}
	return out
}
func EventFrequency(item domain.Observation) map[string]int {
	out := map[string]int{}
	for _, event := range item.Events {
		out[event.Kind]++
	}
	return out
}
func HasEvent(item domain.Observation, kind string) bool {
	for _, event := range item.Events {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
func EventDetails(item domain.Observation) []string {
	out := make([]string, 0, len(item.Events))
	for _, event := range item.Events {
		out = append(out, event.Detail)
	}
	return out
}
func SearchEvent(item domain.Observation, query string) []domain.Event {
	out := make([]domain.Event, 0)
	query = strings.ToLower(query)
	for _, event := range item.Events {
		if strings.Contains(strings.ToLower(event.Detail), query) {
			out = append(out, event)
		}
	}
	return out
}
func OrderedEvents(item domain.Observation) []domain.Event {
	out := append([]domain.Event(nil), item.Events...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func EventCount(item domain.Observation) int { return len(item.Events) }
