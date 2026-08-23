package service

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func NormalizeRequest(target, observer string, frames int) (string, string, int) {
	return strings.TrimSpace(target), strings.TrimSpace(observer), frames
}
func IsQueued(item domain.Observation) bool  { return item.Status == domain.StatusQueued }
func IsReady(item domain.Observation) bool   { return item.Status == domain.StatusReady }
func EventCount(item domain.Observation) int { return len(item.Events) }
func FrameIDs(item domain.Observation) []string {
	ids := make([]string, 0, len(item.Frames))
	for _, frame := range item.Frames {
		ids = append(ids, frame.ID)
	}
	return ids
}
