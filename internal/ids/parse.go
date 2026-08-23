package ids

import "strings"

func IsObservationID(value string) bool       { return strings.HasPrefix(value, "obs-") && len(value) == 10 }
func IsFrameID(value string) bool             { return strings.Contains(value, "-frame-") }
func StripPrefix(value, prefix string) string { return strings.TrimPrefix(value, prefix) }
