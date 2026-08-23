package metrics

import "strconv"

func Label(name string, value uint64) string { return name + "=" + strconv.FormatUint(value, 10) }
func LabelSet(counters map[string]uint64) []string {
	return []string{Label("created", counters["created"]), Label("frames", counters["frames"]), Label("reviews", counters["reviews"])}
}
func Any(counters map[string]uint64) bool { return Total(counters) > 0 }
