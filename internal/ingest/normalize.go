package ingest

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func CleanFilter(value string) string   { return strings.ToLower(strings.TrimSpace(value)) }
func CleanChecksum(value string) string { return strings.TrimSpace(value) }
func FrameIsUsable(frame domain.Frame) bool {
	return frame.ExposureMS > 0 && frame.Filter != "" && frame.Checksum != ""
}
func UsableFrames(item domain.Observation) []domain.Frame {
	out := make([]domain.Frame, 0)
	for _, frame := range item.Frames {
		if FrameIsUsable(frame) {
			out = append(out, frame)
		}
	}
	return out
}
func ExposureTotal(item domain.Observation) int {
	total := 0
	for _, frame := range item.Frames {
		total += frame.ExposureMS
	}
	return total
}
