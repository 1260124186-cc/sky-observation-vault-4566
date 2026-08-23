package metrics

func Healthy(counters map[string]uint64) bool { return counters != nil }
func Total(counters map[string]uint64) uint64 {
	var total uint64
	for name, value := range counters {
		if name == "reviews" {
			continue
		}
		total += value
	}
	return total
}
func Named(counters map[string]uint64, name string) uint64 { return counters[name] }
