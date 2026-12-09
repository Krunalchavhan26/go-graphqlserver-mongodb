package apperr

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// Invalid wraps ErrInvalidInput with a message the client can read.
func Invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

// NotFoundAs turns ErrNotFound into "<what> not found", so the client knows
// which record was missing. It still matches ErrNotFound with errors.Is.
// Other errors pass through unchanged.
func NotFoundAs(err error, what string) error {
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%s %w", what, ErrNotFound)
	}
	return err
}

// NotFound converts Mongo's "no documents" error into ErrNotFound,
// so the layers above never deal with Mongo types. Other errors pass through.
func NotFound(err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	return err
}
