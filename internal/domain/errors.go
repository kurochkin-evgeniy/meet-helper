package domain

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidArgument     = errors.New("invalid argument")
	ErrFileNotFound        = errors.New("file not found")
	ErrUnsupportedFormat   = errors.New("unsupported file format")
	ErrCannotRetry         = errors.New("cannot retry meeting in this status")
	ErrExternalTimeout     = errors.New("external service timeout")
	ErrExternalUnavailable = errors.New("external service unavailable")
	ErrUserAlreadyExists   = errors.New("user already exists")
)
