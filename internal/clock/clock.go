package clock

import "time"

type Clock interface{ Now() time.Time }
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }
func Format(t time.Time) string  { return t.UTC().Format(time.RFC3339Nano) }
