// Package memory provides in-process adapters. Rooms are stored as JSON
// bytes so behaviour (copies, serialisation) matches a remote store.
package memory

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"partygames/internal/domain"
)

type RoomStore struct {
	mu    sync.Mutex
	rooms map[string]roomEntry
}

type roomEntry struct {
	data    []byte
	version int64
	updated time.Time
}

func NewRoomStore() *RoomStore { return &RoomStore{rooms: map[string]roomEntry{}} }

func (s *RoomStore) GetRoom(_ context.Context, code string) (domain.Room, error) {
	s.mu.Lock()
	e, ok := s.rooms[code]
	s.mu.Unlock()
	if !ok {
		return domain.Room{}, domain.ErrNotFound
	}
	var r domain.Room
	err := json.Unmarshal(e.data, &r)
	return r, err
}

func (s *RoomStore) CreateRoom(_ context.Context, r domain.Room) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rooms[r.Code]; ok {
		return domain.ErrConflict
	}
	s.rooms[r.Code] = roomEntry{data, r.Version, r.UpdatedAt}
	return nil
}

func (s *RoomStore) CompareAndSet(_ context.Context, r domain.Room, expected int64) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.rooms[r.Code]
	if !ok {
		return domain.ErrNotFound
	}
	if cur.version != expected {
		return domain.ErrConflict
	}
	s.rooms[r.Code] = roomEntry{data, r.Version, r.UpdatedAt}
	return nil
}

func (s *RoomStore) DeleteRoom(_ context.Context, code string) error {
	s.mu.Lock()
	delete(s.rooms, code)
	s.mu.Unlock()
	return nil
}

func (s *RoomStore) ListIdle(_ context.Context, before time.Time) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for code, e := range s.rooms {
		if e.updated.Before(before) {
			out = append(out, code)
		}
	}
	return out, nil
}
