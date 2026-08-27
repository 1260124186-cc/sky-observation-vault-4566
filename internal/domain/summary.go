package domain

type Summary struct {
	ID        string `json:"id"`
	Target    string `json:"target"`
	Status    Status `json:"status"`
	Captured  int    `json:"captured"`
	Requested int    `json:"requested"`
}

func (o Observation) Summary() Summary {
	return Summary{ID: o.ID, Target: o.Target, Status: o.Status, Captured: len(o.Frames), Requested: o.RequestedFrames}
}
func (s Summary) Complete() bool { return s.Captured >= s.Requested }
