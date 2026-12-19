// Package ws is the realtime room channel.
//
// Protocol (JSON text frames):
//
//	client → server
//	  {"t":"auth","token":"..."}                    first message, within 10s
//	  {"t":"create","gameId":"..."}
//	  {"t":"join","code":"K7M2Q"}                   also used to resume after reconnect
//	  {"t":"leave"} {"t":"start"} {"t":"restart"} {"t":"lobby"}
//	  {"t":"settings","settings":{...}}
//	  {"t":"action","actionId":"a1","data":{...}}
//	  {"t":"ping"}
//	server → client
//	  {"t":"hello","user":{...}}
//	  {"t":"room","room":{...}}                     full per-player view on every change
//	  {"t":"left"}
//	  {"t":"error","code":"...","message":"...","actionId":"..."}
//	  {"t":"pong"}
package ws

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"partygames/gamekit"
	"partygames/internal/app"
	"partygames/internal/domain"
	"partygames/internal/ports"
)

const (
	authTimeout  = 10 * time.Second
	idleTimeout  = 75 * time.Second // client pings every ~25s
	writeTimeout = 10 * time.Second
	maxMsgBytes  = 16 << 10
)

type Gateway struct {
	users   *app.UserService
	rooms   *app.RoomService
	bus     ports.EventBus
	origins []string
	log     *slog.Logger
}

func NewGateway(users *app.UserService, rooms *app.RoomService, bus ports.EventBus, origins []string, log *slog.Logger) *Gateway {
	return &Gateway{users: users, rooms: rooms, bus: bus, origins: origins, log: log}
}

type inMsg struct {
	T        string          `json:"t"`
	Token    string          `json:"token,omitempty"`
	Code     string          `json:"code,omitempty"`
	GameID   string          `json:"gameId,omitempty"`
	ActionID string          `json:"actionId,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
	Settings json.RawMessage `json:"settings,omitempty"`
}

type outMsg struct {
	T        string        `json:"t"`
	User     *domain.User  `json:"user,omitempty"`
	Room     *app.RoomView `json:"room,omitempty"`
	Code     string        `json:"code,omitempty"`
	Message  string        `json:"message,omitempty"`
	ActionID string        `json:"actionId,omitempty"`
	Now      int64         `json:"now,omitempty"` // server unix ms, lets clients correct clock skew for timers
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: g.origins})
	if err != nil {
		return
	}
	c.SetReadLimit(maxMsgBytes)
	s := &session{g: g, c: c}
	s.run(r.Context())
}

type session struct {
	g    *Gateway
	c    *websocket.Conn
	user domain.User

	mu        sync.Mutex
	code      string
	stopWatch func()
}

func (s *session) run(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer s.c.CloseNow()

	if !s.authenticate(ctx) {
		return
	}
	defer s.detach(context.WithoutCancel(ctx))

	for {
		rctx, rcancel := context.WithTimeout(ctx, idleTimeout)
		var m inMsg
		err := wsjson.Read(rctx, s.c, &m)
		rcancel()
		if err != nil {
			return
		}
		s.handle(ctx, m)
	}
}

func (s *session) authenticate(ctx context.Context) bool {
	actx, cancel := context.WithTimeout(ctx, authTimeout)
	defer cancel()
	var m inMsg
	if err := wsjson.Read(actx, s.c, &m); err != nil || m.T != "auth" {
		s.c.Close(websocket.StatusPolicyViolation, "auth required")
		return false
	}
	_, u, err := s.g.users.Authenticate(ctx, m.Token)
	if err != nil {
		s.sendErr(ctx, "", domain.Errf("UNAUTHENTICATED", "Oturum geçersiz"))
		s.c.Close(4001, "unauthenticated")
		return false
	}
	if u == nil {
		s.sendErr(ctx, "", app.ErrProfileRequired)
		s.c.Close(4003, "profile required")
		return false
	}
	s.user = *u
	s.send(ctx, outMsg{T: "hello", User: u})
	return true
}

func (s *session) current() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.code
}

func (s *session) handle(ctx context.Context, m inMsg) {
	uid := s.user.ID
	var err error
	switch m.T {
	case "ping":
		s.send(ctx, outMsg{T: "pong"})
		return
	case "create":
		var code string
		if code, err = s.g.rooms.Create(ctx, s.user, m.GameID); err == nil {
			err = s.attach(ctx, code)
		}
	case "join":
		err = s.attach(ctx, app.NormalizeCode(m.Code))
	case "leave":
		code := s.current()
		s.detach(ctx)
		if code != "" {
			err = s.g.rooms.Leave(ctx, uid, code)
		}
		s.send(ctx, outMsg{T: "left"})
	case "start":
		err = s.inRoom(func(code string) error { return s.g.rooms.Start(ctx, uid, code) })
	case "restart":
		err = s.inRoom(func(code string) error { return s.g.rooms.Restart(ctx, uid, code) })
	case "lobby":
		err = s.inRoom(func(code string) error { return s.g.rooms.BackToLobby(ctx, uid, code) })
	case "settings":
		err = s.inRoom(func(code string) error { return s.g.rooms.UpdateSettings(ctx, uid, code, m.Settings) })
	case "action":
		err = s.inRoom(func(code string) error { return s.g.rooms.Action(ctx, uid, code, m.ActionID, m.Data) })
	default:
		err = domain.Errf("UNKNOWN_MESSAGE", "Bilinmeyen mesaj")
	}
	if err != nil {
		s.sendErr(ctx, m.ActionID, err)
	}
}

func (s *session) inRoom(fn func(code string) error) error {
	code := s.current()
	if code == "" {
		return app.ErrNotMember
	}
	return fn(code)
}

// attach enters a room, subscribes to its changes and pushes the first view.
func (s *session) attach(ctx context.Context, code string) error {
	if s.current() == code {
		s.pushView(ctx, code)
		return nil
	}
	s.detach(ctx)
	if err := s.g.rooms.Enter(ctx, s.user, code); err != nil {
		return err
	}
	ch, unsub := s.g.bus.Subscribe(code)
	wctx, wcancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.code = code
	s.stopWatch = func() { wcancel(); unsub() }
	s.mu.Unlock()

	go func() {
		for {
			select {
			case <-wctx.Done():
				return
			case <-ch:
				s.pushView(wctx, code)
			}
		}
	}()
	s.pushView(ctx, code)
	return nil
}

// detach stops watching the current room and releases presence.
func (s *session) detach(ctx context.Context) {
	s.mu.Lock()
	code, stop := s.code, s.stopWatch
	s.code, s.stopWatch = "", nil
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
	if code != "" {
		if err := s.g.rooms.Exit(ctx, s.user.ID, code); err != nil {
			s.g.log.Warn("room exit", "room", code, "err", err)
		}
	}
}

func (s *session) pushView(ctx context.Context, code string) {
	v, err := s.g.rooms.View(ctx, s.user.ID, code)
	if errors.Is(err, app.ErrRoomNotFound) || errors.Is(err, app.ErrNotMember) {
		s.mu.Lock()
		stale := s.code == code
		if stale {
			s.code = ""
		}
		stop := s.stopWatch
		if stale {
			s.stopWatch = nil
		}
		s.mu.Unlock()
		if stale {
			if stop != nil {
				go stop()
			}
			s.send(ctx, outMsg{T: "left"})
		}
		return
	}
	if err != nil {
		s.g.log.Error("render view", "room", code, "err", err)
		return
	}
	s.send(ctx, outMsg{T: "room", Room: &v, Now: time.Now().UnixMilli()})
}

func (s *session) send(ctx context.Context, m outMsg) {
	wctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	_ = wsjson.Write(wctx, s.c, m)
}

func (s *session) sendErr(ctx context.Context, actionID string, err error) {
	var de *domain.Error
	var ge *gamekit.Error
	m := outMsg{T: "error", ActionID: actionID}
	switch {
	case errors.As(err, &de):
		m.Code, m.Message = de.Code, de.Message
	case errors.As(err, &ge):
		m.Code, m.Message = ge.Code, ge.Message
	default:
		s.g.log.Error("ws request failed", "err", err)
		m.Code, m.Message = "INTERNAL", "Beklenmeyen bir hata oluştu"
	}
	s.send(ctx, m)
}
