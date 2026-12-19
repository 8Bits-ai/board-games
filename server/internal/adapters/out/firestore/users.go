// Package firestore implements user/identity repositories on Cloud Firestore.
// Set FIRESTORE_EMULATOR_HOST to use the local emulator.
package firestore

import (
	"context"

	fs "cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"partygames/internal/domain"
)

const (
	usersCol      = "users"
	identitiesCol = "identities"
)

type Users struct{ c *fs.Client }

func New(ctx context.Context, projectID string) (*Users, error) {
	c, err := fs.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return &Users{c: c}, nil
}

func (u *Users) Close() error { return u.c.Close() }

func notFound(err error) bool { return status.Code(err) == codes.NotFound }

func (u *Users) GetUser(ctx context.Context, id domain.UserID) (domain.User, error) {
	snap, err := u.c.Collection(usersCol).Doc(string(id)).Get(ctx)
	if notFound(err) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	var out domain.User
	err = snap.DataTo(&out)
	return out, err
}

func (u *Users) SaveUser(ctx context.Context, usr domain.User) error {
	_, err := u.c.Collection(usersCol).Doc(string(usr.ID)).Set(ctx, usr)
	return err
}

func (u *Users) DeleteUser(ctx context.Context, id domain.UserID) error {
	_, err := u.c.Collection(usersCol).Doc(string(id)).Delete(ctx)
	return err
}

type identityDoc struct {
	UserID string `firestore:"userId"`
}

func identityKey(provider, subject string) string { return provider + ":" + subject }

func (u *Users) LookupIdentity(ctx context.Context, provider, subject string) (domain.UserID, error) {
	snap, err := u.c.Collection(identitiesCol).Doc(identityKey(provider, subject)).Get(ctx)
	if notFound(err) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	var d identityDoc
	if err := snap.DataTo(&d); err != nil {
		return "", err
	}
	return domain.UserID(d.UserID), nil
}

func (u *Users) LinkIdentity(ctx context.Context, provider, subject string, id domain.UserID) error {
	_, err := u.c.Collection(identitiesCol).Doc(identityKey(provider, subject)).Set(ctx, identityDoc{UserID: string(id)})
	return err
}

func (u *Users) UnlinkIdentity(ctx context.Context, provider, subject string) error {
	_, err := u.c.Collection(identitiesCol).Doc(identityKey(provider, subject)).Delete(ctx)
	return err
}
