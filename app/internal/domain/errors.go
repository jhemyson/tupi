// Package domain defines core business types and sentinel errors
// shared across all domain sub-packages.
package domain

import "errors"

// ErrValidation is the base sentinel error for all validation failures.
// Sub-domain packages wrap this error to allow callers to match with errors.Is().
var ErrValidation = errors.New("validation error")

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")
