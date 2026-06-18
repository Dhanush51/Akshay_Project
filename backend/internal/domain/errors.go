package domain

import "errors"

// Domain-level sentinel errors. The transport layer maps these to HTTP codes,
// keeping business logic free of HTTP concerns.
var (
	ErrNotFound      = errors.New("resource not found")
	ErrUnauthorized  = errors.New("authentication required")
	ErrForbidden     = errors.New("insufficient privileges")
	ErrConflict      = errors.New("resource already exists")
	ErrValidation    = errors.New("validation failed")
	ErrNoQuestions   = errors.New("no matching questions were produced")
	ErrUnsupportedDB = errors.New("unsupported database driver")
)
