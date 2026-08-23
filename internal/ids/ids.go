package ids

import (
	"fmt"
	"sync/atomic"
)

var sequence atomic.Uint64

func NextObservationID() string { return fmt.Sprintf("obs-%06d", sequence.Add(1)) }
func NextFrameID(observationID string, index int) string {
	return fmt.Sprintf("%s-frame-%03d", observationID, index)
}
