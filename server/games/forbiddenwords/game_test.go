package forbiddenwords

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"testing"
	"time"

	"partygames/gamekit"
)

type fakeContent struct{}

func (fakeContent) Load(context.Context, string) ([]byte, error) {
	return []byte(`{"cards":[{"word":"A","forbidden":["x"]},{"word":"B","forbidden":["y"]},{"word":"C","forbidden":["z"]}]}`), nil
}

func newEnv(now time.Time) gamekit.Env {
	return gamekit.Env{Ctx: context.Background(), Now: now, Rand: rand.New(rand.NewPCG(1, 2)), Content: fakeContent{}}
}

func act(t string) json.RawMessage { return json.RawMessage(`{"type":"` + t + `"}`) }

func setup(t *testing.T, settings string) (*State, game, time.Time) {
	t.Helper()
	g := game{}
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	players := []gamekit.Player{{ID: "p1", Name: "Ayşe"}, {ID: "p2", Name: "Ali"}, {ID: "p3", Name: "Can"}, {ID: "p4", Name: "Ece"}}
	s, err := g.Setup(newEnv(now), players, json.RawMessage(settings))
	if err != nil {
		t.Fatal(err)
	}
	return s, g, now
}

func TestTeamsBalancedAndRoles(t *testing.T) {
	s, g, now := setup(t, `{"turnSeconds":60,"rounds":1,"passLimit":1}`)
	if len(s.Teams[0]) != 2 || len(s.Teams[1]) != 2 {
		t.Fatalf("teams not balanced: %v", s.Teams)
	}
	narrator := s.narratorID()
	mate := s.Teams[0][1]
	opp := s.Teams[1][0]

	if err := g.Apply(newEnv(now), s, mate, act("start")); err == nil {
		t.Fatal("non-narrator must not start")
	}
	if err := g.Apply(newEnv(now), s, narrator, act("start")); err != nil {
		t.Fatal(err)
	}
	if v := g.View(s, mate).(view); v.Card != nil || v.Role != "guesser" {
		t.Fatalf("guesser must not see the card: %+v", v)
	}
	if v := g.View(s, opp).(view); v.Card == nil || v.Role != "watcher" {
		t.Fatalf("watcher must see the card: %+v", v)
	}
	if v := g.View(s, narrator).(view); v.Card == nil || v.Role != "narrator" {
		t.Fatalf("narrator must see the card: %+v", v)
	}
}

func TestScoringAndTurnEnd(t *testing.T) {
	s, g, now := setup(t, `{"turnSeconds":30,"rounds":1,"passLimit":1}`)
	n := s.narratorID()
	mate, opp := s.Teams[0][1], s.Teams[1][0]
	env := newEnv(now)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(g.Apply(env, s, n, act("start")))
	must(g.Apply(env, s, n, act("correct")))
	must(g.Apply(env, s, n, act("correct")))
	must(g.Apply(env, s, opp, act("foul")))
	if err := g.Apply(env, s, mate, act("foul")); err == nil {
		t.Fatal("own team must not foul")
	}
	must(g.Apply(env, s, n, act("pass")))
	if err := g.Apply(env, s, n, act("pass")); err == nil {
		t.Fatal("pass limit not enforced")
	}
	if s.Scores[0] != 1 {
		t.Fatalf("score = %d, want 1", s.Scores[0])
	}
	if st := g.Status(s); st.Deadline == nil || !st.Deadline.Equal(now.Add(30*time.Second)) {
		t.Fatalf("deadline = %v", st.Deadline)
	}
	// Actions after time is up are rejected; tick ends the turn.
	late := newEnv(now.Add(31 * time.Second))
	if err := g.Apply(late, s, n, act("correct")); err == nil {
		t.Fatal("action after deadline accepted")
	}
	must(g.Tick(late, s))
	if s.Phase != PhaseReady || s.team() != 1 || s.Last == nil || s.Last.Points != 1 {
		t.Fatalf("turn did not end correctly: phase=%s team=%d last=%+v", s.Phase, s.team(), s.Last)
	}
	// Team B plays and the game finishes after rounds*2 turns.
	must(g.Apply(late, s, s.narratorID(), act("start")))
	must(g.Tick(newEnv(now.Add(70*time.Second)), s))
	if !g.Status(s).Finished {
		t.Fatal("game should be finished")
	}
	if v := g.View(s, n).(view); v.Winner == nil || *v.Winner != 0 {
		t.Fatalf("team A should win: %+v", v.Winner)
	}
}

func TestSkipNarrator(t *testing.T) {
	s, g, now := setup(t, `{"rounds":1}`)
	n := s.narratorID()
	mate, opp := s.Teams[0][1], s.Teams[1][0]
	env := newEnv(now)
	env.Host = opp
	env.Online = map[string]bool{n: true, mate: true, opp: true}

	if err := g.Apply(env, s, mate, act("skip")); err == nil {
		t.Fatal("teammate must not skip an online narrator")
	}
	if err := g.Apply(env, s, opp, act("skip")); err != nil { // host may skip
		t.Fatal(err)
	}
	if s.narratorID() != mate {
		t.Fatalf("narrator = %s, want %s", s.narratorID(), mate)
	}
	// Narrator offline → anyone can skip.
	env.Host = "someone-else"
	env.Online[mate] = false
	if err := g.Apply(env, s, n, act("skip")); err != nil {
		t.Fatal(err)
	}
	if s.narratorID() != n || s.Turn != 0 {
		t.Fatalf("skip must rotate within the team without spending the turn")
	}
}

func TestWrapRoundTrip(t *testing.T) {
	w := gamekit.Wrap[State](game{})
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	players := []gamekit.Player{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	raw, err := w.Setup(newEnv(now), players, nil)
	if err != nil {
		t.Fatal(err)
	}
	var s State
	_ = json.Unmarshal(raw, &s)
	if _, err := w.Apply(newEnv(now), raw, s.narratorID(), act("start")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Apply(newEnv(now), raw, "nobody", act("correct")); err == nil {
		t.Fatal("expected error")
	}
}

func setupLocal(t *testing.T, settings string, members []gamekit.Player, host string) (*State, game, gamekit.Env) {
	t.Helper()
	env := newEnv(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	env.Host = host
	env.Online = map[string]bool{}
	for _, m := range members {
		env.Online[m.ID] = true
	}
	s, err := game{}.Setup(env, members, json.RawMessage(settings))
	if err != nil {
		t.Fatal(err)
	}
	return s, game{}, env
}

const rosters = `"rosters":[["Ayşe","Ali","ayşe ",""],["Can","Ece"]]`

func TestTeamsMode(t *testing.T) {
	phones := []gamekit.Player{{ID: "phoneA"}, {ID: "phoneB"}}
	s, g, env := setupLocal(t, `{"mode":"teams",`+rosters+`}`, phones, "phoneA")
	if len(s.Teams[0]) != 2 || s.Names[s.Teams[0][0]] != "Ayşe" {
		t.Fatalf("roster not cleaned/kept in order: %v %v", s.Teams, s.Names)
	}
	// Team A narrates first: phone A is narrator, phone B watches.
	if v := g.View(s, "phoneA").(view); v.Role != "narrator" || v.MyTeam != 0 {
		t.Fatalf("phone A: %+v", v)
	}
	if v := g.View(s, "phoneB").(view); v.Role != "watcher" || v.MyTeam != 1 {
		t.Fatalf("phone B: %+v", v)
	}
	if err := g.Apply(env, s, "phoneB", act("start")); err == nil {
		t.Fatal("phone B must not start team A's turn")
	}
	if err := g.Apply(env, s, "phoneA", act("start")); err != nil {
		t.Fatal(err)
	}
	if v := g.View(s, "phoneB").(view); v.Card == nil {
		t.Fatal("watcher phone must see the card")
	}
	if err := g.Apply(env, s, "phoneB", act("foul")); err != nil {
		t.Fatal(err)
	}
	if err := g.Apply(env, s, "phoneB", act("correct")); err == nil {
		t.Fatal("watcher phone must not mark correct")
	}
	// Turn passes to team B: roles swap.
	if err := g.Tick(newEnv(env.Now.Add(2*time.Minute)), s); err != nil {
		t.Fatal(err)
	}
	if v := g.View(s, "phoneB").(view); v.Role != "narrator" || v.Narrator.Name != "Can" {
		t.Fatalf("after turn: %+v", v)
	}
}

func TestTeamsModeNeedsTwoPhones(t *testing.T) {
	env := newEnv(time.Now())
	env.Host = "only"
	_, err := game{}.Setup(env, []gamekit.Player{{ID: "only"}}, json.RawMessage(`{"mode":"teams",`+rosters+`}`))
	if err == nil {
		t.Fatal("expected NEED_TWO_PHONES")
	}
}

func TestSingleMode(t *testing.T) {
	s, g, env := setupLocal(t, `{"mode":"single",`+rosters+`}`, []gamekit.Player{{ID: "phone"}, {ID: "watcher"}}, "phone")
	v := g.View(s, "phone").(view)
	if v.Role != "table" {
		t.Fatalf("role = %s, want table", v.Role)
	}
	if g.View(s, "watcher").(view).Role != "spectator" {
		t.Fatal("other members are spectators in single mode")
	}
	for _, a := range []string{"start", "correct", "foul", "pass"} {
		if err := g.Apply(env, s, "phone", act(a)); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	if s.Scores[0] != 0 || len(s.Log) != 3 {
		t.Fatalf("scores=%v log=%v", s.Scores, s.Log)
	}
}

func TestLocalModesNeedRosters(t *testing.T) {
	env := newEnv(time.Now())
	env.Host = "p"
	if _, err := (game{}).Setup(env, []gamekit.Player{{ID: "p"}}, json.RawMessage(`{"mode":"single","rosters":[["A"],["B","C"]]}`)); err == nil {
		t.Fatal("team with one name must be rejected")
	}
}
