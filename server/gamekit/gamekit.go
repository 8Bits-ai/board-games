// Package gamekit is the plugin SDK every game implements.
//
// A game is a deterministic state machine: the server owns the state, feeds
// it player actions and timer ticks, and asks it for a per-player View so
// hidden information (roles, cards) never reaches the wrong client.
//
// Game authors implement Typed[S] with their own state struct and register
// it from init():
//
//	func init() { gamekit.Register(gamekit.Wrap[State](myGame{})) }
package gamekit

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"
)

type PlayerID = string

type Player struct {
	ID   PlayerID `json:"id"`
	Name string   `json:"name"`
}

type Meta struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	PlayersHint     string          `json:"playersHint,omitempty"` // e.g. "4–20 oyuncu · 1 telefon da yeter"
	MinPlayers      int             `json:"minPlayers"`
	MaxPlayers      int             `json:"maxPlayers"`
	DefaultSettings json.RawMessage `json:"defaultSettings"`
}

// ContentLoader gives games access to content packs.
type ContentLoader interface {
	Load(ctx context.Context, packID string) ([]byte, error)
}

// Env is everything a game may use from the outside world. Games must not
// call time.Now or global rand: use Env so play is reproducible and testable.
type Env struct {
	Ctx     context.Context
	Now     time.Time
	Rand    *rand.Rand
	Content ContentLoader
	Host    PlayerID          // room host (may moderate, e.g. skip an absent player)
	Online  map[PlayerID]bool // presence, so games can avoid waiting on absent players
	// Prev is the state of the room's previous game (Setup only; may be nil).
	// Games can use it to carry memory across rematches.
	Prev json.RawMessage
}

type Result struct {
	Winners []PlayerID `json:"winners"`
	Summary string     `json:"summary"`
}

type Status struct {
	Deadline *time.Time // when Tick should be called next (nil = none)
	Finished bool
	Result   *Result
}

// Error is a rule violation reported to the acting player.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func Errf(code, msg string) *Error { return &Error{Code: code, Message: msg} }

// Typed is what game authors implement. Apply/Tick mutate s in place; if
// they return an error the mutation is discarded.
type Typed[S any] interface {
	Meta() Meta
	Setup(env Env, players []Player, settings json.RawMessage) (*S, error)
	Apply(env Env, s *S, by PlayerID, action json.RawMessage) error
	Tick(env Env, s *S) error
	View(s *S, viewer PlayerID) any
	Status(s *S) Status
}

// Game is the type-erased form the server works with. State is opaque JSON,
// so it can be stored in any RoomStore.
type Game interface {
	Meta() Meta
	Setup(env Env, players []Player, settings json.RawMessage) (json.RawMessage, error)
	Apply(env Env, state json.RawMessage, by PlayerID, action json.RawMessage) (json.RawMessage, error)
	Tick(env Env, state json.RawMessage) (json.RawMessage, error)
	View(state json.RawMessage, viewer PlayerID) (any, error)
	Status(state json.RawMessage) (Status, error)
}

// Wrap adapts a Typed game to Game.
func Wrap[S any](g Typed[S]) Game { return wrapped[S]{g} }

type wrapped[S any] struct{ g Typed[S] }

func (w wrapped[S]) decode(raw json.RawMessage) (*S, error) {
	var s S
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (w wrapped[S]) Meta() Meta { return w.g.Meta() }

func (w wrapped[S]) Setup(env Env, players []Player, settings json.RawMessage) (json.RawMessage, error) {
	s, err := w.g.Setup(env, players, settings)
	if err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

func (w wrapped[S]) Apply(env Env, state json.RawMessage, by PlayerID, action json.RawMessage) (json.RawMessage, error) {
	s, err := w.decode(state)
	if err != nil {
		return nil, err
	}
	if err := w.g.Apply(env, s, by, action); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

func (w wrapped[S]) Tick(env Env, state json.RawMessage) (json.RawMessage, error) {
	s, err := w.decode(state)
	if err != nil {
		return nil, err
	}
	if err := w.g.Tick(env, s); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

func (w wrapped[S]) View(state json.RawMessage, viewer PlayerID) (any, error) {
	s, err := w.decode(state)
	if err != nil {
		return nil, err
	}
	return w.g.View(s, viewer), nil
}

func (w wrapped[S]) Status(state json.RawMessage) (Status, error) {
	s, err := w.decode(state)
	if err != nil {
		return Status{}, err
	}
	return w.g.Status(s), nil
}
