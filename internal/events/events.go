package events

import (
	"example.com/skyobservationvault/internal/domain"
	"fmt"
	"time"
)

type Recorder struct{}

func NewRecorder() Recorder { return Recorder{} }
func (Recorder) Created(now time.Time, target string) domain.Event {
	return domain.Event{Kind: "created", Detail: fmt.Sprintf("target=%s", target), At: now}
}
func (Recorder) FrameAdded(now time.Time, frameID string, count int) domain.Event {
	return domain.Event{Kind: "frame_added", Detail: fmt.Sprintf("frame=%s count=%d", frameID, count), At: now}
}
func (Recorder) Reviewed(now time.Time, decision string) domain.Event {
	return domain.Event{Kind: "reviewed", Detail: "decision=" + decision, At: now}
}
func (Recorder) Reset(now time.Time, receipt domain.ResetReceipt) domain.Event {
	detail := "capture requested"
	if receipt.LastFrameID != "" {
		detail += " after="
	}
	return domain.Event{Kind: "reset", Detail: detail, At: now}
}
