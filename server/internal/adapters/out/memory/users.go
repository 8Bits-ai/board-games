package memory

import (
	"context"
	"sync"

	"partygames/internal/domain"
)

// Users implements ports.UserRepo and ports.IdentityRepo in memory
// (local development and tests).
type Users struct {
	mu     sync.Mutex
	users  map[domain.UserID]domain.User
	idents map[string]domain.UserID
}

func NewUsers() *Users {
	return &Users{users: map[domain.UserID]domain.User{}, idents: map[string]domain.UserID{}}
}

func (m *Users) GetUser(_ context.Context, id domain.UserID) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}

func (m *Users) SaveUser(_ context.Context, u domain.User) error {
	m.mu.Lock()
	m.users[u.ID] = u
	m.mu.Unlock()
	return nil
}

func (m *Users) DeleteUser(_ context.Context, id domain.UserID) error {
	m.mu.Lock()
	delete(m.users, id)
	m.mu.Unlock()
	return nil
}

func (m *Users) LookupIdentity(_ context.Context, provider, subject string) (domain.UserID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.idents[provider+":"+subject]
	if !ok {
		return "", domain.ErrNotFound
	}
	return id, nil
}

func (m *Users) LinkIdentity(_ context.Context, provider, subject string, id domain.UserID) error {
	m.mu.Lock()
	m.idents[provider+":"+subject] = id
	m.mu.Unlock()
	return nil
}

func (m *Users) UnlinkIdentity(_ context.Context, provider, subject string) error {
	m.mu.Lock()
	delete(m.idents, provider+":"+subject)
	m.mu.Unlock()
	return nil
}
