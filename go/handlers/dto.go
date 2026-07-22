// Package handlers implements the HTTP API handlers for the phone book service.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D15: net/http + ServeMux Go 1.22+ patterns, no web framework.
//   - D9:  explicit JSON error envelopes, no silent fallbacks.
//   - D7:  responses serialize store.Entry (Go struct with JSON tags).
package handlers

import (
	"errors"

	"github.com/google/uuid"
)

// Maximum field lengths enforced by input validation (P4a). These prevent
// unbounded input from reaching the store layer.
const (
	MaxNameLen  = 255
	MaxPhoneLen = 50
)

// EntryInput is the request DTO for create and update operations.
// It is separate from store.Entry so clients cannot inject id, created_at,
// or updated_at via the JSON payload (D9: fail visibly, no silent overrides).
type EntryInput struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
}

// Sentinel errors for input validation failures (P4a).
var (
	ErrInvalidInput  = errors.New("name and phone_number must be non-empty")
	ErrInputTooLong  = errors.New("name or phone_number exceeds maximum length")
	ErrInvalidEntryID = errors.New("invalid entry ID: must be a valid UUID")
)

// Validate checks that both fields meet the minLength:1 constraint from the
// OpenAPI contract and do not exceed MaxNameLen/MaxPhoneLen (P4a safety).
func (i EntryInput) Validate() error {
	if i.Name == "" || i.PhoneNumber == "" {
		return ErrInvalidInput
	}
	if len(i.Name) > MaxNameLen || len(i.PhoneNumber) > MaxPhoneLen {
		return ErrInputTooLong
	}
	return nil
}

// ValidateEntryID checks that the given id is a valid UUID (P4a safety).
// Path parameters like {id} must be validated before reaching the store to
// prevent malformed queries and ensure explicit error envelopes (D9).
func ValidateEntryID(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrInvalidEntryID
	}
	return nil
}
