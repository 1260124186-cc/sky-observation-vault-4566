package events

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func ByKind(history []domain.Event, kind string) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range history {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}
func DetailContains(history []domain.Event, text string) bool {
	text = strings.ToLower(text)
	for _, event := range history {
		if strings.Contains(strings.ToLower(event.Detail), text) {
			return true
		}
	}
	return false
}
func Kinds(history []domain.Event) []string {
	out := make([]string, 0, len(history))
	for _, event := range history {
		out = append(out, event.Kind)
	}
	return out
}
