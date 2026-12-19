// Package ports defines the outbound ports (driven side) of the hexagon.
// Application services depend only on these interfaces; concrete adapters
// live under internal/adapters/out and are wired in cmd/api.
package ports

import (
	"context"
	"time"

	"partygames/internal/domain"
)

// UserRepo stores user profiles.
type UserRepo interface {
	GetUser(ctx context.Context, id domain.UserID) (domain.User, error) // domain.ErrNotFound
	SaveUser(ctx context.Context, u domain.User) error
	DeleteUser(ctx context.Context, id domain.UserID) error
}

// IdentityRepo maps auth-provider identities to our own user ids.
type IdentityRepo interface {
	LookupIdentity(ctx context.Context, provider, subject string) (domain.UserID, error) // domain.ErrNotFound
	LinkIdentity(ctx context.Context, provider, subject string, id domain.UserID) error
	UnlinkIdentity(ctx context.Context, provider, subject string) error
}

// AuthVerifier verifies client tokens (Firebase ID token, ...).
type AuthVerifier interface {
	Verify(ctx context.Context, token string) (domain.Identity, error)
	// DeleteSubject removes the account at the auth provider (account deletion).
	DeleteSubject(ctx context.Context, subject string) error
}

// RoomStore persists rooms with optimistic concurrency.
type RoomStore interface {
	GetRoom(ctx context.Context, code string) (domain.Room, error) // domain.ErrNotFound
	// CreateRoom fails with domain.ErrConflict if the code is taken.
	CreateRoom(ctx context.Context, r domain.Room) error
	// CompareAndSet writes r only if the stored version equals expected,
	// otherwise domain.ErrConflict.
	CompareAndSet(ctx context.Context, r domain.Room, expected int64) error
	DeleteRoom(ctx context.Context, code string) error
	ListIdle(ctx context.Context, updatedBefore time.Time) ([]string, error)
}

// EventBus fans out "room changed" signals to every server instance.
// Signals carry no payload: subscribers re-read the room and render a
// per-player view, which keeps hidden information on the server.
type EventBus interface {
	Publish(ctx context.Context, code string) error
	// Subscribe returns a channel that receives (coalesced) signals and a
	// cancel function.
	Subscribe(code string) (<-chan struct{}, func())
}

// Scheduler wakes the room service at a room's deadline (turn timers).
type Scheduler interface {
	Schedule(code string, at time.Time)
	Cancel(code string)
}

// ContentRepo loads content packs (word lists, role sets, ...).
type ContentRepo interface {
	Load(ctx context.Context, packID string) ([]byte, error)
}

type Clock interface {
	Now() time.Time
}
