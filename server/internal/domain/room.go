package domain

import (
	"encoding/json"
	"time"
)

type RoomPhase string

const (
	PhaseLobby    RoomPhase = "lobby"
	PhasePlaying  RoomPhase = "playing"
	PhaseFinished RoomPhase = "finished"
)

const (
	MaxMembers       = 20
	recentActionKeep = 64
)

type Member struct {
	ID       UserID    `json:"id"`
	Name     string    `json:"name"`
	Conns    int       `json:"conns"` // open websocket connections (presence)
	JoinedAt time.Time `json:"joinedAt"`
}

// Room is fully JSON-serialisable so it can live in any RoomStore
// (memory now, Redis/Firestore later) and be updated with compare-and-set.
type Room struct {
	Code          string          `json:"code"`
	Version       int64           `json:"version"`
	HostID        UserID          `json:"hostId"`
	GameID        string          `json:"gameId"`
	Phase         RoomPhase       `json:"phase"`
	Members       []Member        `json:"members"`
	Settings      json.RawMessage `json:"settings,omitempty"`
	GameState     json.RawMessage `json:"gameState,omitempty"`
	Seed          int64           `json:"seed"`
	GameNo        int             `json:"gameNo"`             // games started in this room
	LastGame      json.RawMessage `json:"lastGame,omitempty"` // previous game's state, for Env.Prev
	RecentActions []string        `json:"recentActions,omitempty"`
	Deadline      *time.Time      `json:"deadline,omitempty"`    // game timer
	HostCheckAt   *time.Time      `json:"hostCheckAt,omitempty"` // when to hand over host if still offline
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

// NextWake is the earliest time the room needs a server-side tick.
func (r *Room) NextWake() *time.Time {
	switch {
	case r.Deadline == nil:
		return r.HostCheckAt
	case r.HostCheckAt == nil || r.Deadline.Before(*r.HostCheckAt):
		return r.Deadline
	default:
		return r.HostCheckAt
	}
}

func (r *Room) MemberIndex(id UserID) int {
	for i, m := range r.Members {
		if m.ID == id {
			return i
		}
	}
	return -1
}

func (r *Room) IsMember(id UserID) bool { return r.MemberIndex(id) >= 0 }

// SeenAction reports whether a client action id was already applied
// (idempotency for retries after reconnect).
func (r *Room) SeenAction(id string) bool {
	for _, a := range r.RecentActions {
		if a == id {
			return true
		}
	}
	return false
}

func (r *Room) RememberAction(id string) {
	r.RecentActions = append(r.RecentActions, id)
	if n := len(r.RecentActions); n > recentActionKeep {
		r.RecentActions = append([]string(nil), r.RecentActions[n-recentActionKeep:]...)
	}
}
