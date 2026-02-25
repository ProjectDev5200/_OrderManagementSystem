// Package errors defines application-specific error types.
package errors

import (
	"errors"
	"fmt"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderAlreadyCompleted = errors.New("order already completed")
	ErrInvalidOrderID     = errors.New("invalid order ID")
)

// Wrap wraps an error with additional context.
func Wrap(err error, msg string) error {
	return fmt.Errorf("%s: %w", msg, err)
}
