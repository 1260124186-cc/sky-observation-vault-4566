package metrics

import "fmt"

func Line(counters map[string]uint64, name string) string {
	return fmt.Sprintf("%s %d", name, counters[name])
}
func Lines(counters map[string]uint64) []string {
	return []string{Line(counters, "created"), Line(counters, "frames"), Line(counters, "reviews")}
}
