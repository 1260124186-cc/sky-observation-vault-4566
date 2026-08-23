package errorsx

import "errors"

var (
	ErrNotFound    = errors.New("observation not found")
	ErrInvalid     = errors.New("invalid observation request")
	ErrConflict    = errors.New("observation state conflict")
	ErrUnsupported = errors.New("unsupported review decision")
)

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
func IsInvalid(err error) bool  { return errors.Is(err, ErrInvalid) }
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
