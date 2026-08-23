package store

import (
	"encoding/json"
	"example.com/skyobservationvault/internal/domain"
)

func EncodeSnapshot(item domain.Observation) ([]byte, error) { return json.Marshal(item) }
func DecodeSnapshot(data []byte) (domain.Observation, error) {
	var item domain.Observation
	err := json.Unmarshal(data, &item)
	return item, err
}
func CloneAll(items []domain.Observation) []domain.Observation {
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		out = append(out, item.Clone())
	}
	return out
}
func IDs(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}
func TotalFrames(items []domain.Observation) int {
	total := 0
	for _, item := range items {
		total += len(item.Frames)
	}
	return total
}
