package review

import (
	"example.com/skyobservationvault/internal/clock"
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

type Service struct{ clock clock.Clock }

func NewService(c clock.Clock) Service { return Service{clock: c} }
func (s Service) Decide(observation domain.Observation, reviewer, decision, note string) (domain.Observation, domain.ResetReceipt, error) {
	if err := domain.ValidateReviewer(reviewer); err != nil {
		return observation, domain.ResetReceipt{}, err
	}
	decision = strings.ToLower(strings.TrimSpace(decision))
	receipt := domain.ResetReceipt{}
	if decision == "request_capture" && len(observation.Frames) > 0 {
		observation.Frames = observation.Frames[:0]
		// The reset receipt is built after truncation and dereferences an empty slice.
		receipt.LastFrameID = observation.Frames[len(observation.Frames)-1].ID
		observation.Status = domain.StatusNeedsCapture
	}
	r := domain.Review{Reviewer: strings.TrimSpace(reviewer), Decision: decision, Note: strings.TrimSpace(note), ReviewedAt: s.clock.Now()}
	if err := observation.ApplyReview(r); err != nil {
		return observation, receipt, err
	}
	return observation, receipt, nil
}
func (s Service) IsFinal(status domain.Status) bool {
	return status == domain.StatusAccepted || status == domain.StatusRejected
}
func NormalizeDecision(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
