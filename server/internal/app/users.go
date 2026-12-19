package app

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"

	"partygames/internal/domain"
	"partygames/internal/ports"
)

// ConsentVersion is the current version of the privacy notice (aydınlatma
// metni). Bump it when the text changes; users must accept the new one.
const ConsentVersion = "2026-12-v1"

type UserService struct {
	users  ports.UserRepo
	idents ports.IdentityRepo
	auth   ports.AuthVerifier
	clock  ports.Clock
}

func NewUserService(users ports.UserRepo, idents ports.IdentityRepo, auth ports.AuthVerifier, clock ports.Clock) *UserService {
	return &UserService{users: users, idents: idents, auth: auth, clock: clock}
}

var ErrProfileRequired = domain.Errf("PROFILE_REQUIRED", "Önce kaydını tamamla")

func newUserID() domain.UserID {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return domain.UserID(strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)))
}

// Authenticate verifies the token. user is nil when the identity is valid but
// has not completed sign-up yet.
func (s *UserService) Authenticate(ctx context.Context, token string) (domain.Identity, *domain.User, error) {
	id, err := s.auth.Verify(ctx, token)
	if err != nil {
		return domain.Identity{}, nil, domain.ErrUnauthenticated
	}
	uid, err := s.idents.LookupIdentity(ctx, id.Provider, id.Subject)
	if errors.Is(err, domain.ErrNotFound) {
		return id, nil, nil
	}
	if err != nil {
		return id, nil, err
	}
	u, err := s.users.GetUser(ctx, uid)
	if errors.Is(err, domain.ErrNotFound) {
		return id, nil, nil
	}
	if err != nil {
		return id, nil, err
	}
	return id, &u, nil
}

// Register completes sign-up: display name + accepted privacy notice.
func (s *UserService) Register(ctx context.Context, id domain.Identity, displayName, consent string) (domain.User, error) {
	if consent != ConsentVersion {
		return domain.User{}, domain.Errf("CONSENT_REQUIRED", "Aydınlatma metnini onaylaman gerekiyor")
	}
	name, err := domain.NormalizeDisplayName(displayName)
	if err != nil {
		return domain.User{}, err
	}
	if _, err := s.idents.LookupIdentity(ctx, id.Provider, id.Subject); err == nil {
		return domain.User{}, domain.Errf("ALREADY_REGISTERED", "Bu hesap zaten kayıtlı")
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, err
	}
	now := s.clock.Now()
	u := domain.User{ID: newUserID(), DisplayName: name, CreatedAt: now, ConsentVersion: consent, ConsentAt: now}
	if err := s.users.SaveUser(ctx, u); err != nil {
		return domain.User{}, err
	}
	if err := s.idents.LinkIdentity(ctx, id.Provider, id.Subject, u.ID); err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (s *UserService) Rename(ctx context.Context, u domain.User, displayName string) (domain.User, error) {
	name, err := domain.NormalizeDisplayName(displayName)
	if err != nil {
		return u, err
	}
	u.DisplayName = name
	return u, s.users.SaveUser(ctx, u)
}

// Delete removes all personal data we hold and the auth-provider account
// (KVKK right to erasure; also required by the App Store).
func (s *UserService) Delete(ctx context.Context, id domain.Identity, u domain.User) error {
	if err := s.users.DeleteUser(ctx, u.ID); err != nil {
		return err
	}
	if err := s.idents.UnlinkIdentity(ctx, id.Provider, id.Subject); err != nil {
		return err
	}
	return s.auth.DeleteSubject(ctx, id.Subject)
}

// Export returns everything we store about the user (KVKK md. 11).
func (s *UserService) Export(_ context.Context, id domain.Identity, u domain.User) map[string]any {
	return map[string]any{
		"profile":  u,
		"identity": map[string]string{"provider": id.Provider, "subject": id.Subject},
		"note":     "E-posta/telefon bilgilerin kimlik doğrulama sağlayıcısında (Firebase) tutulur; sunucumuzda saklanmaz.",
	}
}
