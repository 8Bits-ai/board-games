package domain

import "errors"

// Sentinel errors used across ports. Adapters must translate their own
// errors (Firestore NotFound, Redis nil, ...) into these.
var (
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrUnauthenticated = errors.New("unauthenticated")
)

// Error is a user-facing error with a stable machine-readable code.
// Clients switch on Code; Message is a Turkish human-readable fallback.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func Errf(code, msg string) *Error { return &Error{Code: code, Message: msg} }
