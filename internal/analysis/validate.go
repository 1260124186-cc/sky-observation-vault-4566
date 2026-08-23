package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func ValidTarget(value string) bool   { return domain.ValidateTarget(value) == nil }
func ValidObserver(value string) bool { return domain.ValidateObserver(value) == nil }
func ValidFrame(frame domain.Frame) bool {
	return domain.ValidateFrame(frame.ExposureMS, frame.Filter, frame.Checksum) == nil
}
func ValidReview(review *domain.Review) bool {
	return review != nil && strings.TrimSpace(review.Reviewer) != "" && strings.TrimSpace(review.Decision) != ""
}
func ValidObservation(item domain.Observation) bool { return item.Validate() == nil }
func InvalidFrames(item domain.Observation) []domain.Frame {
	out := make([]domain.Frame, 0)
	for _, frame := range item.Frames {
		if !ValidFrame(frame) {
			out = append(out, frame)
		}
	}
	return out
}
func AllFramesValid(item domain.Observation) bool { return len(InvalidFrames(item)) == 0 }
