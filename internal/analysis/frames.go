package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
)

func FrameIDs(item domain.Observation) []string {
	out := make([]string, 0, len(item.Frames))
	for _, frame := range item.Frames {
		out = append(out, frame.ID)
	}
	return out
}
func FrameChecksums(item domain.Observation) []string {
	out := make([]string, 0, len(item.Frames))
	for _, frame := range item.Frames {
		out = append(out, frame.Checksum)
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
func ExposureAverage(item domain.Observation) float64 {
	if len(item.Frames) == 0 {
		return 0
	}
	return float64(ExposureTotal(item)) / float64(len(item.Frames))
}
func SortFrames(item domain.Observation) []domain.Frame {
	out := append([]domain.Frame(nil), item.Frames...)
	sort.Slice(out, func(i, j int) bool { return out[i].CapturedAt.Before(out[j].CapturedAt) })
	return out
}
func FirstFrame(item domain.Observation) domain.Frame {
	if len(item.Frames) == 0 {
		return domain.Frame{}
	}
	return item.Frames[0]
}
func LastFrame(item domain.Observation) domain.Frame {
	if len(item.Frames) == 0 {
		return domain.Frame{}
	}
	return item.Frames[len(item.Frames)-1]
}
