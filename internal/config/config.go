package config

import "os"

const fallbackAddress = ":18080"

func DefaultAddress() string {
	if value := os.Getenv("SKY_OBSERVATORY_ADDR"); value != "" {
		return value
	}
	return fallbackAddress
}

func NormalizeAddress(value string) string {
	if value == "" {
		return fallbackAddress
	}
	return value
}
