package app_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"partygames/gamekit"
	_ "partygames/games/all"
	"partygames/internal/adapters/out/content"
	"partygames/internal/adapters/out/memory"
	"partygames/internal/app"
	"partygames/internal/domain"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *fakeClock) Add(d time.Duration) { c.mu.Lock(); c.now = c.now.Add(d); c.mu.Unlock() }

type fakeSched struct{ at map[string]time.Time }

func (s *fakeSched) Schedule(code string, at time.Time) { s.at[code] = at }
func (s *fakeSched) Cancel(code string)                 { delete(s.at, code) }

func newSvc() (*app.RoomService, *fakeClock, *fakeSched, *memory.Bus) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	sched := &fakeSched{at: map[string]time.Time{}}
	bus := memory.NewBus()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := app.NewRoomService(memory.NewRoomStore(), bus, sched, clock, content.Embedded{}, gamekit.Default, log)
	return svc, clock, sched, bus
}

func user(id string) domain.User { return domain.User{ID: domain.UserID(id), DisplayName: "U-" + id} }

func TestRoomLifecycle(t *testing.T) {
	ctx := context.Background()
	svc, clock, sched, bus := newSvc()

	host := user("h")
	code, err := svc.Create(ctx, host, "yasakli-kelime")
	if err != nil {
		t.Fatal(err)
	}
	ch, unsub := bus.Subscribe(code)
	defer unsub()

	for _, u := range []domain.User{host, user("a"), user("b")} {
		if err := svc.Enter(ctx, u, code); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-ch:
	default:
		t.Fatal("expected a change signal")
	}

	if err := svc.Start(ctx, host.ID, code); err == nil {
		t.Fatal("3 players must not be enough")
	}
	if err := svc.Enter(ctx, user("c"), code); err != nil {
		t.Fatal(err)
	}
	if err := svc.Start(ctx, "a", code); err == nil {
		t.Fatal("non-host must not start")
	}
	if err := svc.Start(ctx, host.ID, code); err != nil {
		t.Fatal(err)
	}
	if err := svc.Enter(ctx, user("late"), code); err == nil {
		t.Fatal("new players must not join a running game")
	}

	// Find the narrator from the host's view and start a turn.
	v, err := svc.View(ctx, host.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	var gv struct {
		Narrator struct{ ID string } `json:"narrator"`
		Scores   [2]int              `json:"scores"`
		Phase    string              `json:"phase"`
	}
	reread := func(uid domain.UserID) {
		t.Helper()
		v, err := svc.View(ctx, uid, code)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(v.Game)
		_ = json.Unmarshal(b, &gv)
	}
	reread(host.ID)
	n := domain.UserID(gv.Narrator.ID)
	_ = v

	if err := svc.Action(ctx, n, code, "x1", json.RawMessage(`{"type":"start"}`)); err != nil {
		t.Fatal(err)
	}
	if _, ok := sched.at[code]; !ok {
		t.Fatal("turn deadline not scheduled")
	}
	// Same actionId twice → applied once.
	for range 2 {
		if err := svc.Action(ctx, n, code, "x2", json.RawMessage(`{"type":"correct"}`)); err != nil {
			t.Fatal(err)
		}
	}
	reread(n)
	if gv.Scores[0]+gv.Scores[1] != 1 {
		t.Fatalf("idempotency broken, scores=%v", gv.Scores)
	}

	// Timer fires → turn ends, deadline cleared.
	clock.Add(61 * time.Second)
	svc.Tick(ctx, code)
	reread(n)
	if gv.Phase != "ready" {
		t.Fatalf("phase = %s, want ready", gv.Phase)
	}
	if _, ok := sched.at[code]; ok {
		t.Fatal("deadline should be cancelled after turn end")
	}

	// Host leaves → host passes to an online member.
	if err := svc.Leave(ctx, host.ID, code); err != nil {
		t.Fatal(err)
	}
	v, err = svc.View(ctx, "a", code)
	if err != nil {
		t.Fatal(err)
	}
	if v.HostID == host.ID || v.HostID == "" {
		t.Fatalf("host not migrated: %s", v.HostID)
	}
	if _, err := svc.View(ctx, host.ID, code); err != app.ErrNotMember {
		t.Fatalf("left member should not see room, got %v", err)
	}
}

func TestOfflineHostHandsOver(t *testing.T) {
	ctx := context.Background()
	svc, clock, sched, _ := newSvc()
	host, a := user("h"), user("a")
	code, _ := svc.Create(ctx, host, "yasakli-kelime")
	_ = svc.Enter(ctx, host, code)
	_ = svc.Enter(ctx, a, code)

	// Host's phone locks: countdown starts.
	_ = svc.Exit(ctx, host.ID, code)
	at, ok := sched.at[code]
	if !ok || !at.Equal(clock.Now().Add(60*time.Second)) {
		t.Fatalf("host check not scheduled: %v %v", ok, at)
	}

	// Host comes back within the grace period: nothing changes.
	clock.Add(30 * time.Second)
	_ = svc.Enter(ctx, host, code)
	if _, ok := sched.at[code]; ok {
		t.Fatal("host check should be cancelled when host is back")
	}

	// Host leaves for good this time.
	_ = svc.Exit(ctx, host.ID, code)
	clock.Add(59 * time.Second)
	svc.Tick(ctx, code) // early: no hand-over
	v, _ := svc.View(ctx, a.ID, code)
	if v.HostID != host.ID {
		t.Fatal("host handed over too early")
	}
	clock.Add(2 * time.Second)
	svc.Tick(ctx, code)
	v, _ = svc.View(ctx, a.ID, code)
	if v.HostID != a.ID {
		t.Fatalf("host = %s, want a", v.HostID)
	}
	if v.Members[0].ID != host.ID || v.Members[0].Online {
		t.Fatalf("old host should stay as an offline member: %+v", v.Members[0])
	}
}

func TestPresenceAndEmptyRoomDeleted(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newSvc()
	u := user("solo")
	code, _ := svc.Create(ctx, u, "yasakli-kelime")
	_ = svc.Enter(ctx, u, code)
	v, _ := svc.View(ctx, u.ID, code)
	if !v.Members[0].Online {
		t.Fatal("should be online")
	}
	_ = svc.Exit(ctx, u.ID, code)
	v, _ = svc.View(ctx, u.ID, code)
	if v.Members[0].Online {
		t.Fatal("should be offline after exit")
	}
	_ = svc.Leave(ctx, u.ID, code)
	if _, err := svc.View(ctx, u.ID, code); err != app.ErrRoomNotFound {
		t.Fatalf("empty room should be deleted, got %v", err)
	}
}
