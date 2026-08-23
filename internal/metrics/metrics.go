package metrics

import "sync/atomic"

type Counters struct {
	Created atomic.Uint64
	Frames  atomic.Uint64
	Reviews atomic.Uint64
}

func NewCounters() *Counters { return &Counters{} }
func (c *Counters) Snapshot() map[string]uint64 {
	return map[string]uint64{"created": c.Created.Load(), "frames": c.Frames.Load(), "reviews": c.Reviews.Load()}
}
