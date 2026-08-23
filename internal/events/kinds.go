package events

func Known(kind string) bool {
	switch kind {
	case "created", "frame_added", "reviewed", "reset":
		return true
	}
	return false
}
func IsMutation(kind string) bool { return kind != "" && kind != "read" }
func CountKind(kinds []string, target string) int {
	n := 0
	for _, kind := range kinds {
		if kind == target {
			n++
		}
	}
	return n
}
