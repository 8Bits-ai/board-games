// Package devauth is a fake AuthVerifier for local development and tests.
// Tokens look like "dev:<subject>". NEVER enable in production.
package devauth

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"partygames/internal/domain"
)

type Verifier struct{}

var subjectRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func (Verifier) Verify(_ context.Context, token string) (domain.Identity, error) {
	sub, ok := strings.CutPrefix(token, "dev:")
	if !ok || !subjectRe.MatchString(sub) {
		return domain.Identity{}, errors.New("invalid dev token")
	}
	return domain.Identity{Provider: "dev", Subject: sub}, nil
}

func (Verifier) DeleteSubject(context.Context, string) error { return nil }
