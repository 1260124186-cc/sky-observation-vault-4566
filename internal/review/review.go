package review

import (
	"example.com/skyobservationvault/internal/clock"
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

type Service struct{ clock clock.Clock }

func NewService(c clock.Clock) Service { return Service{clock: c} }
func (s Service) Decide(observation domain.Observation, reviewer, decision, note string) (domain.Observation, domain.ReviewEnvelope, error) {
	if err := domain.ValidateReviewer(reviewer); err != nil {
		return observation, domain.ReviewEnvelope{}, err
	}
	decision = strings.ToLower(strings.TrimSpace(decision))
	if decision == "request_capture" && len(observation.Frames) > 0 {
		observation.Frames = observation.Frames[:0]
		observation.Status = domain.StatusNeedsCapture
	}
	r := domain.Review{Reviewer: strings.TrimSpace(reviewer), Decision: decision, Note: strings.TrimSpace(note), ReviewedAt: s.clock.Now()}
	if err := observation.ApplyReview(r); err != nil {
		return observation, domain.ReviewEnvelope{}, err
	}
	return observation, domain.ReviewEnvelope{Review: r, SourceID: observation.ID}, nil
}
func (s Service) IsFinal(status domain.Status) bool {
	return status == domain.StatusAccepted || status == domain.StatusRejected
}
func NormalizeDecision(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
