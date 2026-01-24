package db

// ErrInvalidRequest is returned when a request fails validation.
var ErrInvalidRequest = ErrInvalid("invalid request")

type ErrInvalid string

func (e ErrInvalid) Error() string { return string(e) }
