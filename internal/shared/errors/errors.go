package domainErrs

import "errors"

var (
	ErrEventNotFound       = errors.New("event not found")
	ErrEventAppendFailed   = errors.New("failed to append event")
	ErrEventLoadFailed     = errors.New("failed to load events")
	ErrStreamAlreadyExists = errors.New("event stream already exists")
)
