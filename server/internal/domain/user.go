package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// UserID is our own identifier. It is intentionally NOT the auth provider's
// subject (e.g. Firebase UID) so the auth provider can be swapped later via
// the identity mapping.
type UserID string

// User holds the minimum personal data we keep (KVKK: data minimisation).
// E-mail / phone stay with the auth provider and are not copied here.
type User struct {
	ID             UserID    `json:"id" firestore:"id"`
	DisplayName    string    `json:"displayName" firestore:"displayName"`
	CreatedAt      time.Time `json:"createdAt" firestore:"createdAt"`
	ConsentVersion string    `json:"consentVersion" firestore:"consentVersion"`
	ConsentAt      time.Time `json:"consentAt" firestore:"consentAt"`
}

// Identity is what an auth provider tells us about a verified token.
type Identity struct {
	Provider string // "firebase", "dev", ...
	Subject  string // provider-specific user id
	Email    string
	Name     string
}

// NormalizeDisplayName trims and validates a display name.
func NormalizeDisplayName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	if n < 2 || n > 24 {
		return "", Errf("INVALID_NAME", "Görünen ad 2-24 karakter olmalı")
	}
	return s, nil
}
