package domain

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrInsufficientStock = errors.New("insufficient non-expired stock")
	ErrCreditExceeded    = errors.New("customer credit limit exceeded")
	ErrValidation        = errors.New("validation failed")
)
