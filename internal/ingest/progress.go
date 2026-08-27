package ingest

import "example.com/skyobservationvault/internal/domain"

func ProgressPercent(item domain.Observation) int {
	if item.RequestedFrames == 0 {
		return 0
	}
	return len(item.Frames) * 100 / item.RequestedFrames
}
func IsComplete(item domain.Observation) bool { return len(item.Frames) >= item.RequestedFrames }
func FrameLabels(item domain.Observation) []string {
	labels := make([]string, 0, len(item.Frames))
	for _, frame := range item.Frames {
		labels = append(labels, frame.Filter+":"+frame.ID)
	}
	return labels
}
