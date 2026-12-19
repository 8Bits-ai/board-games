// Package firebaseauth verifies Firebase ID tokens (Google, Apple, e-mail,
// phone sign-in all produce the same token). Set FIREBASE_AUTH_EMULATOR_HOST
// to use the local emulator.
package firebaseauth

import (
	"context"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"

	"partygames/internal/domain"
)

type Verifier struct{ c *auth.Client }

func New(ctx context.Context, projectID string) (*Verifier, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	c, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}
	return &Verifier{c: c}, nil
}

func (v *Verifier) Verify(ctx context.Context, token string) (domain.Identity, error) {
	t, err := v.c.VerifyIDToken(ctx, token)
	if err != nil {
		return domain.Identity{}, err
	}
	id := domain.Identity{Provider: "firebase", Subject: t.UID}
	if e, ok := t.Claims["email"].(string); ok {
		id.Email = e
	}
	if n, ok := t.Claims["name"].(string); ok {
		id.Name = n
	}
	return id, nil
}

func (v *Verifier) DeleteSubject(ctx context.Context, subject string) error {
	err := v.c.DeleteUser(ctx, subject)
	if auth.IsUserNotFound(err) {
		return nil
	}
	return err
}
