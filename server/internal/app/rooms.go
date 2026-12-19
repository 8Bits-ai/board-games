package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	mrand "math/rand/v2"
	"strings"
	"time"

	"partygames/gamekit"
	"partygames/internal/domain"
	"partygames/internal/ports"
)

type GameRegistry interface {
	Get(id string) (gamekit.Game, bool)
}

// RoomService owns the room lifecycle. Every mutation is a read → modify →
// compare-and-set loop, so the same code works with one instance (memory
// store) or many (shared store such as Redis).
type RoomService struct {
	store   ports.RoomStore
	bus     ports.EventBus
	sched   ports.Scheduler
	clock   ports.Clock
	content ports.ContentRepo
	games   GameRegistry
	log     *slog.Logger

	IdleTTL   time.Duration
	HostGrace time.Duration // how long an offline host keeps the role
}

func NewRoomService(store ports.RoomStore, bus ports.EventBus, sched ports.Scheduler, clock ports.Clock,
	content ports.ContentRepo, games GameRegistry, log *slog.Logger) *RoomService {
	return &RoomService{store: store, bus: bus, sched: sched, clock: clock, content: content,
		games: games, log: log, IdleTTL: 2 * time.Hour, HostGrace: 60 * time.Second}
}

var (
	errNoop       = errors.New("noop")
	errDeleteRoom = errors.New("delete room")
)

var (
	ErrRoomNotFound = domain.Errf("ROOM_NOT_FOUND", "Oda bulunamadı")
	ErrNotMember    = domain.Errf("NOT_MEMBER", "Bu odada değilsin")
	ErrNotHost      = domain.Errf("NOT_HOST", "Bunu sadece oda sahibi yapabilir")
)

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O, 1/I

func newCode() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b)
}

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// Create makes a new room with u as host. The caller should then Enter it.
func (s *RoomService) Create(ctx context.Context, u domain.User, gameID string) (string, error) {
	g, ok := s.games.Get(gameID)
	if !ok {
		return "", domain.Errf("UNKNOWN_GAME", "Böyle bir oyun yok")
	}
	now := s.clock.Now()
	for range 8 {
		r := domain.Room{
			Code:      newCode(),
			Version:   1,
			HostID:    u.ID,
			GameID:    gameID,
			Phase:     domain.PhaseLobby,
			Members:   []domain.Member{{ID: u.ID, Name: u.DisplayName, JoinedAt: now}},
			Settings:  g.Meta().DefaultSettings,
			Seed:      mrand.Int64(),
			CreatedAt: now,
			UpdatedAt: now,
		}
		err := s.store.CreateRoom(ctx, r)
		if errors.Is(err, domain.ErrConflict) {
			continue
		}
		if err != nil {
			return "", err
		}
		return r.Code, nil
	}
	return "", domain.Errf("BUSY", "Oda oluşturulamadı, tekrar dene")
}

// Enter joins the room if needed and marks one more open connection.
func (s *RoomService) Enter(ctx context.Context, u domain.User, code string) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		i := r.MemberIndex(u.ID)
		if i < 0 {
			if r.Phase != domain.PhaseLobby {
				return domain.Errf("GAME_IN_PROGRESS", "Oyun başladı, bitince katılabilirsin")
			}
			if len(r.Members) >= domain.MaxMembers {
				return domain.Errf("ROOM_FULL", "Oda dolu")
			}
			r.Members = append(r.Members, domain.Member{ID: u.ID, Name: u.DisplayName, JoinedAt: now})
			i = len(r.Members) - 1
		}
		r.Members[i].Name = u.DisplayName
		r.Members[i].Conns++
		s.armHostCheck(r, now)
		return nil
	})
	return err
}

// Exit marks one connection closed. The member stays in the room so they can
// reconnect (e.g. phone locked, network switch).
func (s *RoomService) Exit(ctx context.Context, uid domain.UserID, code string) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		i := r.MemberIndex(uid)
		if i < 0 || r.Members[i].Conns == 0 {
			return errNoop
		}
		r.Members[i].Conns--
		s.armHostCheck(r, now)
		return nil
	})
	if errors.Is(err, ErrRoomNotFound) {
		return nil
	}
	return err
}

// Leave removes the member. Host passes to the next member; an empty room is
// deleted.
func (s *RoomService) Leave(ctx context.Context, uid domain.UserID, code string) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		i := r.MemberIndex(uid)
		if i < 0 {
			return errNoop
		}
		r.Members = append(r.Members[:i], r.Members[i+1:]...)
		if len(r.Members) == 0 {
			return errDeleteRoom
		}
		if r.HostID == uid {
			r.HostID = r.Members[0].ID
			migrateHost(r)
		}
		s.armHostCheck(r, now)
		return nil
	})
	return err
}

func (s *RoomService) UpdateSettings(ctx context.Context, uid domain.UserID, code string, settings json.RawMessage) error {
	var obj map[string]any
	if err := json.Unmarshal(settings, &obj); err != nil {
		return domain.Errf("INVALID_SETTINGS", "Ayarlar geçersiz")
	}
	_, err := s.mutate(ctx, code, func(r *domain.Room, _ time.Time) error {
		if r.HostID != uid {
			return ErrNotHost
		}
		if r.Phase == domain.PhasePlaying {
			return domain.Errf("GAME_IN_PROGRESS", "Oyun sürerken ayar değiştirilemez")
		}
		r.Settings = settings
		return nil
	})
	return err
}

func (s *RoomService) Start(ctx context.Context, uid domain.UserID, code string) error {
	return s.start(ctx, uid, code, false)
}

// Restart deals a fresh game mid-play (e.g. someone revealed their role by
// accident). Host only; same settings and players, new roles and deck.
func (s *RoomService) Restart(ctx context.Context, uid domain.UserID, code string) error {
	return s.start(ctx, uid, code, true)
}

func (s *RoomService) start(ctx context.Context, uid domain.UserID, code string, restart bool) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		if r.HostID != uid {
			return ErrNotHost
		}
		if r.Phase == domain.PhasePlaying && !restart {
			return domain.Errf("GAME_IN_PROGRESS", "Oyun zaten başladı")
		}
		g, err := s.game(r)
		if err != nil {
			return err
		}
		meta := g.Meta()
		if n := len(r.Members); n < meta.MinPlayers || n > meta.MaxPlayers {
			return domain.Errf("PLAYER_COUNT", "Bu oyun için oyuncu sayısı uygun değil")
		}
		players := make([]gamekit.Player, len(r.Members))
		for i, m := range r.Members {
			players[i] = gamekit.Player{ID: string(m.ID), Name: m.Name}
		}
		if r.GameState != nil { // "play again" straight from the result screen
			r.LastGame = r.GameState
		}
		env := s.env(ctx, r, now)
		env.Prev = r.LastGame
		state, err := g.Setup(env, players, r.Settings)
		if err != nil {
			return err
		}
		r.GameState = state
		r.GameNo++
		r.Phase = domain.PhasePlaying
		r.RecentActions = nil
		return s.syncStatus(g, r)
	})
	return err
}

// Action applies a player action. actionID makes retries idempotent.
func (s *RoomService) Action(ctx context.Context, uid domain.UserID, code, actionID string, data json.RawMessage) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		if !r.IsMember(uid) {
			return ErrNotMember
		}
		if r.Phase != domain.PhasePlaying {
			return domain.Errf("NOT_PLAYING", "Oyun şu an oynanmıyor")
		}
		if actionID != "" && r.SeenAction(actionID) {
			return errNoop
		}
		g, err := s.game(r)
		if err != nil {
			return err
		}
		state, err := g.Apply(s.env(ctx, r, now), r.GameState, string(uid), data)
		if err != nil {
			return err
		}
		r.GameState = state
		if actionID != "" {
			r.RememberAction(actionID)
		}
		return s.syncStatus(g, r)
	})
	return err
}

// BackToLobby ends/abandons the current game (host only).
func (s *RoomService) BackToLobby(ctx context.Context, uid domain.UserID, code string) error {
	_, err := s.mutate(ctx, code, func(r *domain.Room, _ time.Time) error {
		if r.HostID != uid {
			return ErrNotHost
		}
		if r.Phase == domain.PhaseLobby {
			return errNoop
		}
		r.Phase = domain.PhaseLobby
		if r.GameState != nil {
			r.LastGame = r.GameState
		}
		r.GameState = nil
		r.Deadline = nil
		return nil
	})
	return err
}

// Tick is called by the Scheduler at the room's NextWake: game timers and
// host hand-over.
func (s *RoomService) Tick(ctx context.Context, code string) {
	_, err := s.mutate(ctx, code, func(r *domain.Room, now time.Time) error {
		changed := false
		if r.HostCheckAt != nil && !now.Before(*r.HostCheckAt) {
			r.HostCheckAt = nil
			migrateHost(r)
			changed = true
		}
		if r.Phase == domain.PhasePlaying && r.Deadline != nil && !now.Before(*r.Deadline) {
			g, err := s.game(r)
			if err != nil {
				return err
			}
			state, err := g.Tick(s.env(ctx, r, now), r.GameState)
			if err != nil {
				return err
			}
			r.GameState = state
			if err := s.syncStatus(g, r); err != nil {
				return err
			}
			changed = true
		}
		if !changed {
			if w := r.NextWake(); w != nil { // early wake-up: re-arm
				s.sched.Schedule(r.Code, *w)
			}
			return errNoop
		}
		return nil
	})
	if err != nil && !errors.Is(err, ErrRoomNotFound) {
		s.log.Error("room tick failed", "room", code, "err", err)
	}
}

// Cleanup deletes rooms idle for longer than IdleTTL.
func (s *RoomService) Cleanup(ctx context.Context) {
	codes, err := s.store.ListIdle(ctx, s.clock.Now().Add(-s.IdleTTL))
	if err != nil {
		s.log.Error("list idle rooms", "err", err)
		return
	}
	for _, c := range codes {
		if err := s.store.DeleteRoom(ctx, c); err == nil {
			s.sched.Cancel(c)
			_ = s.bus.Publish(ctx, c)
		}
	}
}

type MemberView struct {
	ID     domain.UserID `json:"id"`
	Name   string        `json:"name"`
	Online bool          `json:"online"`
}

type RoomView struct {
	Code     string           `json:"code"`
	Version  int64            `json:"version"`
	GameNo   int              `json:"gameNo"`
	GameID   string           `json:"gameId"`
	Phase    domain.RoomPhase `json:"phase"`
	HostID   domain.UserID    `json:"hostId"`
	Me       domain.UserID    `json:"me"`
	Members  []MemberView     `json:"members"`
	Settings json.RawMessage  `json:"settings,omitempty"`
	Game     any              `json:"game"`
}

// View renders the room for one member, including their private game view.
func (s *RoomService) View(ctx context.Context, uid domain.UserID, code string) (RoomView, error) {
	r, err := s.store.GetRoom(ctx, NormalizeCode(code))
	if errors.Is(err, domain.ErrNotFound) {
		return RoomView{}, ErrRoomNotFound
	}
	if err != nil {
		return RoomView{}, err
	}
	if !r.IsMember(uid) {
		return RoomView{}, ErrNotMember
	}
	v := RoomView{Code: r.Code, Version: r.Version, GameNo: r.GameNo, GameID: r.GameID, Phase: r.Phase,
		HostID: r.HostID, Me: uid, Settings: r.Settings}
	for _, m := range r.Members {
		v.Members = append(v.Members, MemberView{ID: m.ID, Name: m.Name, Online: m.Conns > 0})
	}
	if len(r.GameState) > 0 {
		g, err := s.game(&r)
		if err != nil {
			return RoomView{}, err
		}
		if v.Game, err = g.View(r.GameState, string(uid)); err != nil {
			return RoomView{}, err
		}
	}
	return v, nil
}

// --- internals ---

func (s *RoomService) game(r *domain.Room) (gamekit.Game, error) {
	g, ok := s.games.Get(r.GameID)
	if !ok {
		return nil, domain.Errf("UNKNOWN_GAME", "Böyle bir oyun yok")
	}
	return g, nil
}

func (s *RoomService) env(ctx context.Context, r *domain.Room, now time.Time) gamekit.Env {
	online := make(map[gamekit.PlayerID]bool, len(r.Members))
	for _, m := range r.Members {
		online[string(m.ID)] = m.Conns > 0
	}
	return gamekit.Env{
		Ctx:     ctx,
		Now:     now,
		Rand:    mrand.New(mrand.NewPCG(uint64(r.Seed), uint64(r.Version))),
		Content: s.content,
		Host:    string(r.HostID),
		Online:  online,
	}
}

// armHostCheck starts the hand-over countdown when the host is offline while
// someone else is online, and cancels it when the host is back.
func (s *RoomService) armHostCheck(r *domain.Room, now time.Time) {
	i := r.MemberIndex(r.HostID)
	if i >= 0 && r.Members[i].Conns > 0 {
		r.HostCheckAt = nil
		return
	}
	if r.HostCheckAt != nil {
		return
	}
	for _, m := range r.Members {
		if m.Conns > 0 {
			at := now.Add(s.HostGrace)
			r.HostCheckAt = &at
			return
		}
	}
}

// migrateHost hands the host role to the first online member if the current
// host is offline (or gone).
func migrateHost(r *domain.Room) {
	if i := r.MemberIndex(r.HostID); i >= 0 && r.Members[i].Conns > 0 {
		return
	}
	for _, m := range r.Members {
		if m.Conns > 0 {
			r.HostID = m.ID
			return
		}
	}
}

func (s *RoomService) syncStatus(g gamekit.Game, r *domain.Room) error {
	st, err := g.Status(r.GameState)
	if err != nil {
		return err
	}
	r.Deadline = st.Deadline
	if st.Finished {
		r.Phase = domain.PhaseFinished
		r.Deadline = nil
	}
	return nil
}

func (s *RoomService) mutate(ctx context.Context, code string, fn func(r *domain.Room, now time.Time) error) (domain.Room, error) {
	code = NormalizeCode(code)
	for range 10 {
		r, err := s.store.GetRoom(ctx, code)
		if errors.Is(err, domain.ErrNotFound) {
			return r, ErrRoomNotFound
		}
		if err != nil {
			return r, err
		}
		prev := r.Version
		now := s.clock.Now()
		err = fn(&r, now)
		switch {
		case errors.Is(err, errNoop):
			return r, nil
		case errors.Is(err, errDeleteRoom):
			if err := s.store.DeleteRoom(ctx, code); err != nil {
				return r, err
			}
			s.sched.Cancel(code)
			_ = s.bus.Publish(ctx, code)
			return r, nil
		case err != nil:
			return r, err
		}
		r.Version = prev + 1
		r.UpdatedAt = now
		err = s.store.CompareAndSet(ctx, r, prev)
		if errors.Is(err, domain.ErrConflict) {
			continue // someone else won the race; retry on fresh state
		}
		if err != nil {
			return r, err
		}
		if w := r.NextWake(); w != nil {
			s.sched.Schedule(code, *w)
		} else {
			s.sched.Cancel(code)
		}
		if err := s.bus.Publish(ctx, code); err != nil {
			s.log.Warn("publish room change", "room", code, "err", err)
		}
		return r, nil
	}
	return domain.Room{}, domain.Errf("BUSY", "Oda meşgul, tekrar dene")
}
