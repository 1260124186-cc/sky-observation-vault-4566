package domain

import (
	"example.com/skyobservationvault/internal/errorsx"
	"regexp"
	"strings"
)

var targetPattern = regexp.MustCompile(`^[A-Za-z0-9+\- ]{2,32}$`)

func ValidateTarget(target string) error {
	if !targetPattern.MatchString(strings.TrimSpace(target)) {
		return errorsx.ErrInvalid
	}
	return nil
}
func ValidateObserver(observer string) error {
	if len(strings.TrimSpace(observer)) < 2 || len(observer) > 64 {
		return errorsx.ErrInvalid
	}
	return nil
}
func ValidateFrame(exposure int, filter, checksum string) error {
	if exposure < 50 || exposure > 600000 || strings.TrimSpace(filter) == "" || len(strings.TrimSpace(checksum)) < 4 {
		return errorsx.ErrInvalid
	}
	return nil
}
func ValidateReviewer(name string) error {
	if len(strings.TrimSpace(name)) < 2 {
		return errorsx.ErrInvalid
	}
	return nil
}
