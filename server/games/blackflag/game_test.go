package blackflag

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"partygames/gamekit"
)

func env(seed uint64) gamekit.Env {
	return gamekit.Env{Ctx: context.Background(), Rand: rand.New(rand.NewPCG(seed, 7)), Online: map[string]bool{}}
}

func players(n int) []gamekit.Player {
	out := make([]gamekit.Player, n)
	for i := range out {
		out[i] = gamekit.Player{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("P%d", i)}
	}
	return out
}

const mod = "p0" // room host = moderator in these tests

func setupWith(t *testing.T, n int, seed uint64, settings string) (*State, gamekit.Env) {
	t.Helper()
	e := env(seed)
	e.Host = mod
	s, err := game{}.Setup(e, players(n), json.RawMessage(settings))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range s.Seats {
		e.Online[id] = true
	}
	return s, e
}

// newGame starts a digital game and skips the reveal.
func newGame(t *testing.T, n int, seed uint64) (*State, gamekit.Env) {
	t.Helper()
	s, e := setupWith(t, n, seed, "")
	do(t, s, e, mod, map[string]any{"type": "begin"})
	return s, e
}

func do(t *testing.T, s *State, e gamekit.Env, by string, a map[string]any) {
	t.Helper()
	b, _ := json.Marshal(a)
	if err := (game{}).Apply(e, s, by, b); err != nil {
		t.Fatalf("%s %v: %v", by, a, err)
	}
}

func try(s *State, e gamekit.Env, by string, a map[string]any) error {
	b, _ := json.Marshal(a)
	return game{}.Apply(e, s, by, b)
}

func byRole(s *State, role string) []string {
	var out []string
	for _, id := range s.Seats {
		if s.Roles[id] == role {
			out = append(out, id)
		}
	}
	return out
}

func voteAll(t *testing.T, s *State, e gamekit.Env, yes bool) {
	t.Helper()
	do(t, s, e, mod, map[string]any{"type": "open_vote"})
	for _, id := range s.voters() {
		do(t, s, e, id, map[string]any{"type": "vote", "yes": yes})
	}
	do(t, s, e, mod, map[string]any{"type": "close_vote"})
}

func TestRoleCountsAndKnowledge(t *testing.T) {
	for n, want := range map[int]int{5: 1, 6: 1, 7: 2, 8: 2, 9: 3, 10: 3} {
		s, _ := newGame(t, n, uint64(n))
		if got := len(byRole(s, RoleMutineer)); got != want {
			t.Errorf("%d players: %d mutineers, want %d", n, got, want)
		}
		if len(byRole(s, RoleKarasakal)) != 1 {
			t.Errorf("%d players: need exactly one Karasakal", n)
		}
	}
	s, e := setupWith(t, 7, 1, "") // still in the reveal phase
	k := byRole(s, RoleKarasakal)[0]
	m := byRole(s, RoleMutineer)[0]
	l := byRole(s, RoleLoyal)[0]
	known := func(viewer string) map[string]string {
		out := map[string]string{}
		for _, p := range (game{}).View(s, viewer).(view).Players {
			if p.Role != "" {
				out[p.ID] = p.Role
			}
		}
		return out
	}
	if r := known(m); len(r) != 3 || r[k] != RoleKarasakal {
		t.Fatalf("mutineer should know both mutineers and Karasakal: %v", r)
	}
	if r := known(k); len(r) != 1 {
		t.Fatalf("Karasakal must know nobody: %v", r)
	}
	if r := known(l); len(r) != 1 {
		t.Fatalf("loyal must know nobody: %v", r)
	}
	// One-time reveal: gone after "ack", and gone for everyone once play begins.
	do(t, s, e, m, map[string]any{"type": "ack"})
	if r := known(m); len(r) != 1 {
		t.Fatalf("allies must disappear after ack: %v", r)
	}
	m2 := byRole(s, RoleMutineer)[1]
	do(t, s, e, mod, map[string]any{"type": "begin"})
	if r := known(m2); len(r) != 1 {
		t.Fatalf("allies must disappear when play begins: %v", r)
	}
}

func TestTableRevealShowsNothing(t *testing.T) {
	s, _ := setupWith(t, 7, 1, `{"reveal":"table"}`)
	m := byRole(s, RoleMutineer)[0]
	for _, p := range (game{}).View(s, m).(view).Players {
		if p.ID != m && p.Role != "" {
			t.Fatal("table reveal: the app must not show allies")
		}
	}
}

func TestTableVote(t *testing.T) {
	s, e := setupWith(t, 5, 2, `{"vote":"table"}`)
	do(t, s, e, mod, map[string]any{"type": "begin"})
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
	// The captain may change the nominee while the table discusses.
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[1]})
	if s.Nominee != s.eligible()[1] || s.Phase != PhaseVoteReady {
		t.Fatalf("re-nomination failed: phase=%s", s.Phase)
	}
	do(t, s, e, mod, map[string]any{"type": "open_vote"})
	if s.Phase != PhaseTableVote {
		t.Fatalf("phase = %s", s.Phase)
	}
	if err := try(s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]}); err == nil {
		t.Fatal("nominee must be locked once the vote opens")
	}
	if err := try(s, e, s.Seats[1], map[string]any{"type": "vote", "yes": true}); err == nil {
		t.Fatal("no phone votes at the table")
	}
	notMod := s.Seats[0]
	if notMod == mod {
		notMod = s.Seats[1]
	}
	if err := try(s, e, notMod, map[string]any{"type": "table_result", "yes": true}); err == nil {
		t.Fatal("only the moderator records the result")
	}
	do(t, s, e, mod, map[string]any{"type": "table_result", "yes": false})
	if s.Storm != 1 || s.LastVote == nil || !s.LastVote.Table || s.LastVote.Passed {
		t.Fatalf("rejected table vote not applied: storm=%d last=%+v", s.Storm, s.LastVote)
	}
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
	do(t, s, e, mod, map[string]any{"type": "open_vote"})
	do(t, s, e, mod, map[string]any{"type": "table_result", "yes": true})
	if s.Phase != PhaseCaptain {
		t.Fatalf("passed table vote should go to the captain, phase=%s", s.Phase)
	}
}

func TestDigitalVoteModeratorFlow(t *testing.T) {
	s, e := newGame(t, 5, 4)
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
	var voter string
	for _, id := range s.voters() {
		if id != mod {
			voter = id
			break
		}
	}
	if err := try(s, e, voter, map[string]any{"type": "vote", "yes": true}); err == nil {
		t.Fatal("voting before the moderator opens it")
	}
	if err := try(s, e, voter, map[string]any{"type": "open_vote"}); err == nil {
		t.Fatal("only the moderator opens the vote")
	}
	do(t, s, e, mod, map[string]any{"type": "open_vote"})
	do(t, s, e, voter, map[string]any{"type": "vote", "yes": true})
	if s.Phase != PhaseVote {
		t.Fatal("vote must stay open until the moderator closes it")
	}
	if v := (game{}).View(s, s.Seats[2]).(view); v.LastVote != nil || v.VotesCast != 1 {
		t.Fatal("individual votes must stay hidden while open")
	}
	do(t, s, e, mod, map[string]any{"type": "close_vote"}) // others abstain
	if s.LastVote == nil || !s.LastVote.Passed {
		t.Fatal("1-0 should pass")
	}
}

func TestModeratorNotPlaying(t *testing.T) {
	e := env(1)
	e.Host = "p0"
	s, err := game{}.Setup(e, players(6), json.RawMessage(`{"moderatorPlays":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, in := s.Roles["p0"]; in || len(s.Seats) != 5 {
		t.Fatalf("moderator must not get a role: seats=%v", s.Seats)
	}
	if v := (game{}).View(s, "p0").(view); v.MyRole != "" {
		t.Fatal("moderator view must have no role")
	}
	if _, err := (game{}).Setup(e, players(5), json.RawMessage(`{"moderatorPlays":false}`)); err == nil {
		t.Fatal("4 players + moderator is too few")
	}
}

func TestGovernmentRound(t *testing.T) {
	s, e := newGame(t, 5, 3)
	cap := s.Captain
	nominee := s.eligible()[0]
	if err := try(s, e, nominee, map[string]any{"type": "nominate", "target": cap}); err == nil {
		t.Fatal("only the captain nominates")
	}
	do(t, s, e, cap, map[string]any{"type": "nominate", "target": nominee})
	voteAll(t, s, e, true)
	if s.Phase != PhaseCaptain || len(s.Hand) != 3 {
		t.Fatalf("phase=%s hand=%v", s.Phase, s.Hand)
	}
	// Hand is private to the captain.
	if v := (game{}).View(s, nominee).(view); v.Hand != nil {
		t.Fatal("nominee must not see the captain's hand")
	}
	discarded := s.Hand[0]
	do(t, s, e, cap, map[string]any{"type": "discard", "index": 0})
	// The discard is secret: no one else can learn it, not even from the log.
	for _, id := range s.Seats {
		if id == cap {
			continue
		}
		b, _ := json.Marshal((game{}).View(s, id))
		if last := s.Events[len(s.Events)-1]; last.Kind != "discard" || last.Card != "" {
			t.Fatalf("discard log leaks the card: %+v", last)
		}
		if id != nominee && strings.Contains(string(b), `"hand"`) {
			t.Fatalf("%s sees a hand: %s", id, b)
		}
	}
	_ = discarded
	if len(s.Hand) != 2 || s.Phase != PhaseHelm {
		t.Fatalf("helm phase expected, hand=%v", s.Hand)
	}
	before := s.Ports + s.Flags
	do(t, s, e, nominee, map[string]any{"type": "play", "index": 0})
	if s.Ports+s.Flags != before+1 {
		t.Fatal("a card must be enacted")
	}
	if s.PrevHelm != nominee {
		t.Fatal("term limit not recorded")
	}
	if s.Phase == PhaseNominate && slicesContains(s.eligible(), nominee) {
		t.Fatal("last helmsman must not be eligible")
	}
}

func TestCaptainTermLimit(t *testing.T) {
	for _, n := range []int{5, 7} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { captainTermLimit(t, n) })
	}
}

// No cross loop: at every table size, the next captain can't hand the helm
// straight back to the captain who just nominated him.
func captainTermLimit(t *testing.T, n int) {
	s, e := newGame(t, n, 3)
	cap, nominee := s.Captain, s.eligible()[0]
	do(t, s, e, cap, map[string]any{"type": "nominate", "target": nominee})
	voteAll(t, s, e, true)
	s.Hand = []string{CardPort, CardPort, CardPort} // no power, no win
	do(t, s, e, cap, map[string]any{"type": "discard", "index": 0})
	do(t, s, e, nominee, map[string]any{"type": "play", "index": 0})
	if s.Phase != PhaseNominate {
		t.Fatalf("phase=%s", s.Phase)
	}
	el := s.eligible()
	if slicesContains(el, cap) || slicesContains(el, nominee) {
		t.Fatalf("last captain and helmsman must be term-limited with %d alive: %v", n, el)
	}
}

func TestPowerTrackHasTwoPlanks(t *testing.T) {
	for _, n := range []int{5, 7, 9} {
		tr := powers(n)
		if tr[3] != PowerPlank || tr[4] != PowerPlank || tr[FlagsToWin-1] != "" {
			t.Fatalf("%d players: %v", n, tr)
		}
	}
}

func TestNonPlayingModeratorCanAdvance(t *testing.T) {
	e := env(1)
	e.Host = "p0"
	s, err := game{}.Setup(e, players(6), json.RawMessage(`{"moderatorPlays":false}`))
	if err != nil {
		t.Fatal(err)
	}
	do(t, s, e, "p0", map[string]any{"type": "begin"})
	for _, id := range s.Seats {
		e.Online[id] = id != s.Captain
	}
	do(t, s, e, "p0", map[string]any{"type": "advance"})
	if s.Round != 2 {
		t.Fatal("moderator should be able to skip an offline captain")
	}
}

func slicesContains(l []string, x string) bool {
	for _, v := range l {
		if v == x {
			return true
		}
	}
	return false
}

func TestStormAndFlyingDutchman(t *testing.T) {
	s, e := newGame(t, 6, 5)
	for i := range StormLimit {
		do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
		voteAll(t, s, e, false)
		if i < StormLimit-1 && s.Storm != i+1 {
			t.Fatalf("storm = %d", s.Storm)
		}
	}
	if s.Storm != 0 || s.Ports+s.Flags != 1 {
		t.Fatalf("Dutchman should play the top card: storm=%d ports=%d flags=%d", s.Storm, s.Ports, s.Flags)
	}
	last := s.Events[len(s.Events)-1]
	if last.Kind != "dutchman" {
		t.Fatalf("last event = %+v", last)
	}
}

func TestKarasakalAtTheHelmWins(t *testing.T) {
	s, e := newGame(t, 5, 9)
	k := byRole(s, RoleKarasakal)[0]
	s.Flags = KarasakalDanger
	if s.Captain == k {
		s.nextRound()
	}
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": k})
	voteAll(t, s, e, true)
	if s.Winner != TeamFlag || s.WinReason != "karasakal_helm" {
		t.Fatalf("winner=%s reason=%s", s.Winner, s.WinReason)
	}
}

func TestPlankingKarasakalWins(t *testing.T) {
	s, e := newGame(t, 5, 11)
	k := byRole(s, RoleKarasakal)[0]
	if s.Captain == k {
		s.nextRound()
	}
	s.Phase, s.Power = PhasePower, PowerPlank
	do(t, s, e, s.Captain, map[string]any{"type": "power", "target": k})
	if s.Winner != TeamCrew || s.WinReason != "karasakal_plank" {
		t.Fatalf("winner=%s reason=%s", s.Winner, s.WinReason)
	}
}

func TestShackle(t *testing.T) {
	s, e := newGame(t, 7, 13)
	cap := s.Captain
	target := s.eligible()[0]
	s.Phase, s.Power = PhasePower, PowerShackle
	do(t, s, e, cap, map[string]any{"type": "power", "target": target})
	if slicesContains(s.eligible(), target) && s.Captain != target {
		t.Fatal("shackled player must not be nominated")
	}
	if s.canVote(target) {
		t.Fatal("shackled player must not vote")
	}
	do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
	if err := try(s, e, target, map[string]any{"type": "vote", "yes": true}); err == nil {
		t.Fatal("shackled vote accepted")
	}
	voteAll(t, s, e, false) // completes without the shackled player
	if s.Phase != PhaseNominate || !s.canVote(target) {
		t.Fatal("shackles should expire after one round")
	}
}

func TestAdvanceOnlyWhenStalled(t *testing.T) {
	s, e := newGame(t, 5, 17)
	other := s.Seats[1]
	if err := try(s, e, other, map[string]any{"type": "advance"}); err == nil {
		t.Fatal("must not skip an online captain")
	}
	e.Online[s.Captain] = false
	old := s.Captain
	do(t, s, e, other, map[string]any{"type": "advance"})
	if s.Captain == old {
		t.Fatal("offline captain should be skipped")
	}
}

// Random legal play must always finish without errors or stuck states.
func TestRandomGamesTerminate(t *testing.T) {
	g := game{}
	for seed := range uint64(300) {
		n := 5 + int(seed%6)
		settings := []string{`{}`, `{"vote":"table"}`}[seed%2]
		s, e := setupWith(t, n, seed, settings)
		do(t, s, e, mod, map[string]any{"type": "begin"})
		r := rand.New(rand.NewPCG(seed, 99))
		for step := 0; s.Phase != PhaseOver; step++ {
			if step > 2000 {
				t.Fatalf("seed %d: game did not end", seed)
			}
			var by string
			a := map[string]any{}
			switch s.Phase {
			case PhaseNominate:
				el := s.eligible()
				by, a = s.Captain, map[string]any{"type": "nominate", "target": el[r.IntN(len(el))]}
			case PhaseVoteReady:
				by, a = mod, map[string]any{"type": "open_vote"}
			case PhaseTableVote:
				by, a = mod, map[string]any{"type": "table_result", "yes": r.IntN(3) > 0}
			case PhaseVote:
				by, a = mod, map[string]any{"type": "close_vote"}
				for _, id := range s.voters() {
					if _, ok := s.Votes[id]; !ok {
						by, a = id, map[string]any{"type": "vote", "yes": r.IntN(3) > 0}
						break
					}
				}
			case PhaseCaptain:
				by, a = s.Captain, map[string]any{"type": "discard", "index": r.IntN(len(s.Hand))}
			case PhaseHelm:
				by, a = s.Nominee, map[string]any{"type": "play", "index": r.IntN(len(s.Hand))}
			case PhasePower:
				var targets []string
				for _, id := range s.Seats {
					if s.alive(id) && id != s.Captain {
						targets = append(targets, id)
					}
				}
				by, a = s.Captain, map[string]any{"type": "power", "target": targets[r.IntN(len(targets))]}
			}
			b, _ := json.Marshal(a)
			if err := g.Apply(e, s, by, b); err != nil {
				t.Fatalf("seed %d step %d phase %s: %v", seed, step, s.Phase, err)
			}
			if total := len(s.Deck) + len(s.Discard) + len(s.Hand) + s.Ports + s.Flags; total != portCards+flagCards {
				t.Fatalf("seed %d: card count %d", seed, total)
			}
		}
		if g.Status(s).Result == nil || len(g.Status(s).Result.Winners) == 0 {
			t.Fatalf("seed %d: no winners", seed)
		}
	}
}

// Karasakal knows his pirates only in 5–6 player games (digital reveal).
func TestKarasakalKnowsInSmallGames(t *testing.T) {
	for n, want := range map[int]bool{5: true, 6: true, 7: false, 10: false} {
		s, _ := setupWith(t, n, 3, `{"reveal":"digital","moderatorPlays":true}`)
		k := byRole(s, RoleKarasakal)[0]
		v := (game{}).View(s, k).(view)
		seen := 0
		for _, p := range v.Players {
			if p.ID != k && p.Role != "" {
				if p.Role == RoleLoyal {
					t.Fatalf("n=%d: Karasakal must never see a miço", n)
				}
				seen++
			}
		}
		if got := seen > 0; got != want || v.KarasakalKnows != want {
			t.Fatalf("n=%d: Karasakal sees %d allies, knows=%v, want %v", n, seen, v.KarasakalKnows, want)
		}
	}
}

// Seats follow the lobby's seat order; captaincy rotates along it.
func TestSeatOrderFromLobby(t *testing.T) {
	order := []string{"p3", "p0", "p4", "p1", "p2"}
	b, _ := json.Marshal(map[string]any{"seatOrder": order})
	for seed := uint64(0); seed < 20; seed++ {
		s, e := setupWith(t, 5, seed, string(b))
		if !slices.Equal(s.Seats, order) {
			t.Fatalf("seats=%v want %v", s.Seats, order)
		}
		do(t, s, e, mod, map[string]any{"type": "begin"})
		first := s.Captain
		want := order[(slices.Index(order, first)+1)%len(order)]
		if v := (game{}).View(s, first).(view); v.NextCaptain != want {
			t.Fatalf("nextCaptain=%s want %s", v.NextCaptain, want)
		}
		do(t, s, e, s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]})
		voteAll(t, s, e, false)
		if s.Captain != want {
			t.Fatalf("captain=%s want %s", s.Captain, want)
		}
	}
}
