package domain

func CanReview(status Status) bool {
	return status == StatusQueued || status == StatusCapturing || status == StatusReady || status == StatusNeedsCapture
}
func CanAddFrame(status Status) bool { return status != StatusAccepted && status != StatusRejected }
func IsTerminal(status Status) bool  { return status == StatusAccepted || status == StatusRejected }
