package ws_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"partygames/gamekit"
	_ "partygames/games/all"
	"partygames/internal/adapters/in/ws"
	"partygames/internal/adapters/out/content"
	"partygames/internal/adapters/out/devauth"
	"partygames/internal/adapters/out/memory"
	"partygames/internal/adapters/out/sysclock"
	"partygames/internal/app"
	"partygames/internal/domain"
)

type msg struct {
	T    string `json:"t"`
	Code string `json:"code"`
	Room *struct {
		Code    string            `json:"code"`
		Phase   string            `json:"phase"`
		Members []json.RawMessage `json:"members"`
		Game    *struct {
			Role     string          `json:"role"`
			Phase    string          `json:"phase"`
			Card     json.RawMessage `json:"card"`
			Narrator struct{ ID string }
		} `json:"game"`
	} `json:"room"`
}

type client struct {
	t *testing.T
	c *websocket.Conn
}

func (c *client) send(v any) {
	c.t.Helper()
	if err := wsjson.Write(context.Background(), c.c, v); err != nil {
		c.t.Fatal(err)
	}
}

// until reads messages until pred matches.
func (c *client) until(pred func(m msg) bool) msg {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		var m msg
		if err := wsjson.Read(ctx, c.c, &m); err != nil {
			c.t.Fatalf("waiting for message: %v", err)
		}
		if pred(m) {
			return m
		}
	}
}

func TestRoomOverWebSocket(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	users := memory.NewUsers()
	userSvc := app.NewUserService(users, users, devauth.Verifier{}, sysclock.Clock{})
	bus := memory.NewBus()
	var rooms *app.RoomService
	sched := memory.NewScheduler(func(code string) { rooms.Tick(context.Background(), code) })
	rooms = app.NewRoomService(memory.NewRoomStore(), bus, sched, sysclock.Clock{}, content.Embedded{}, gamekit.Default, log)

	names := []string{"ayse", "ali", "can", "ece"}
	for _, n := range names {
		if _, err := userSvc.Register(ctx, domain.Identity{Provider: "dev", Subject: n}, n, app.ConsentVersion); err != nil {
			t.Fatal(err)
		}
	}

	srv := httptest.NewServer(ws.NewGateway(userSvc, rooms, bus, []string{"*"}, log))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")

	dial := func(sub string) *client {
		c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {srv.URL}}})
		if err != nil {
			t.Fatal(err)
		}
		cl := &client{t, c}
		cl.send(map[string]string{"t": "auth", "token": "dev:" + sub})
		cl.until(func(m msg) bool { return m.T == "hello" })
		return cl
	}

	// Unregistered identity is rejected with PROFILE_REQUIRED.
	{
		c, _, err := websocket.Dial(ctx, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		cl := &client{t, c}
		cl.send(map[string]string{"t": "auth", "token": "dev:stranger"})
		m := cl.until(func(m msg) bool { return m.T == "error" })
		if m.Code != "PROFILE_REQUIRED" {
			t.Fatalf("got %s", m.Code)
		}
	}

	host := dial("ayse")
	host.send(map[string]string{"t": "create", "gameId": "yasakli-kelime"})
	code := host.until(func(m msg) bool { return m.T == "room" }).Room.Code

	clients := map[string]*client{"ayse": host}
	for _, n := range names[1:] {
		c := dial(n)
		c.send(map[string]string{"t": "join", "code": strings.ToLower(code)})
		c.until(func(m msg) bool { return m.T == "room" })
		clients[n] = c
	}
	host.until(func(m msg) bool { return m.Room != nil && len(m.Room.Members) == 4 })

	host.send(map[string]string{"t": "start"})
	views := map[string]msg{}
	for n, c := range clients {
		views[n] = c.until(func(m msg) bool { return m.Room != nil && m.Room.Game != nil })
	}

	// Narrator starts the turn.
	var narratorName string
	for n, v := range views {
		if v.Room.Game.Role == "narrator" {
			narratorName = n
		}
	}
	if narratorName == "" {
		t.Fatal("no narrator")
	}
	clients[narratorName].send(map[string]any{"t": "action", "actionId": "s1", "data": map[string]string{"type": "start"}})

	for n, c := range clients {
		m := c.until(func(m msg) bool { return m.Room != nil && m.Room.Game != nil && m.Room.Game.Phase == "active" })
		g := m.Room.Game
		hasCard := len(g.Card) > 0 && string(g.Card) != "null"
		if g.Role == "guesser" && hasCard {
			t.Fatalf("%s (guesser) can see the card", n)
		}
		if g.Role != "guesser" && !hasCard {
			t.Fatalf("%s (%s) should see the card", n, g.Role)
		}
	}

	// Reconnect: a dropped client joins again and gets the current view.
	var guesser string
	for n, v := range views {
		if v.Room.Game.Role == "guesser" {
			guesser = n
		}
	}
	clients[guesser].c.CloseNow()
	re := dial(guesser)
	re.send(map[string]string{"t": "join", "code": code})
	m := re.until(func(m msg) bool { return m.T == "room" })
	if m.Room.Game == nil || m.Room.Game.Phase != "active" {
		t.Fatal("resume did not restore the running game")
	}

	// Wrong-role action returns an error, not a crash.
	re.send(map[string]any{"t": "action", "actionId": "bad", "data": map[string]string{"type": "correct"}})
	if e := re.until(func(m msg) bool { return m.T == "error" }); e.Code != "NOT_NARRATOR" {
		t.Fatalf("got %s", e.Code)
	}
}
