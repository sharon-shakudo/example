// Package handlers implements the HTTP API handlers for the phone book service.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D15: net/http + ServeMux Go 1.22+ patterns, no web framework.
//   - D9:  explicit JSON error envelopes, no silent fallbacks.
//   - D7:  responses serialize store.Entry (Go struct with JSON tags).
package handlers

import "errors"

// EntryInput is the request DTO for create and update operations.
// It is separate from store.Entry so clients cannot inject id, created_at,
// or updated_at via the JSON payload (D9: fail visibly, no silent overrides).
type EntryInput struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
}

// ErrInvalidInput is returned when name or phone_number is empty.
var ErrInvalidInput = errors.New("name and phone_number must be non-empty")

// Validate checks that both fields meet the minLength:1 constraint from the
// OpenAPI contract (proto/phone_book.yaml EntryInput schema).
func (i EntryInput) Validate() error {
	if i.Name == "" || i.PhoneNumber == "" {
		return ErrInvalidInput
	}
	return nil
}
