package analysis

import "example.com/skyobservationvault/internal/domain"

func CopyObservation(item domain.Observation) domain.Observation { return item.Clone() }
func CopyObservations(items []domain.Observation) []domain.Observation {
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		out = append(out, item.Clone())
	}
	return out
}
func CopyFrames(item domain.Observation) []domain.Frame {
	out := make([]domain.Frame, 0, len(item.Frames))
	for _, frame := range item.Frames {
		out = append(out, frame)
	}
	return out
}
func CopyEvents(item domain.Observation) []domain.Event {
	out := make([]domain.Event, 0, len(item.Events))
	for _, event := range item.Events {
		out = append(out, event)
	}
	return out
}
func CopyReview(item domain.Observation) *domain.Review {
	if item.Review == nil {
		return nil
	}
	review := *item.Review
	return &review
}
func EmptyObservation() domain.Observation {
	return domain.Observation{Frames: []domain.Frame{}, Events: []domain.Event{}}
}
func EmptyFrame() domain.Frame { return domain.Frame{} }
