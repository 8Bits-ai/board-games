// Package forbiddenwords is a team word-guessing game: the narrator explains
// a word without saying it or its forbidden words while their team guesses
// out loud; the opposing team sees the card and can press "foul".
// Players are expected to be in the same physical room.
package forbiddenwords

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"partygames/gamekit"
)

const ID = "yasakli-kelime"

const (
	PhaseReady    = "ready"
	PhaseActive   = "active"
	PhaseFinished = "finished"
)

// Play modes: who holds which phone.
const (
	ModePersonal = "personal" // every player joins with their own phone
	ModeTeams    = "teams"    // one phone per team, passed to that team's narrator
	ModeSingle   = "single"   // one phone for everyone, passed hand to hand
)

type Settings struct {
	TurnSeconds int    `json:"turnSeconds"`
	Rounds      int    `json:"rounds"`    // each team narrates once per round
	PassLimit   int    `json:"passLimit"` // per turn
	Pack        string `json:"pack"`
	Mode        string `json:"mode"`
	// Rosters are player names per team for the teams/single modes (players
	// without an account of their own).
	Rosters [2][]string `json:"rosters"`
	// TeamDevices are the room members holding team A's and team B's phone
	// (teams mode). Empty → host is A, the next member is B.
	TeamDevices [2]string `json:"teamDevices"`
}

var defaults = Settings{TurnSeconds: 60, Rounds: 3, PassLimit: 3, Pack: "tr-genel", Mode: ModePersonal,
	Rosters: [2][]string{{}, {}}}

const (
	maxRoster  = 10
	maxNameLen = 24
)

type Card struct {
	Word      string   `json:"word"`
	Forbidden []string `json:"forbidden"`
}

type LogEntry struct {
	Word   string `json:"word"`
	Result string `json:"result"` // correct | pass | foul
}

type TurnSummary struct {
	Team     int        `json:"team"`
	Narrator string     `json:"narrator"`
	Points   int        `json:"points"`
	Log      []LogEntry `json:"log"`
}

type State struct {
	Settings   Settings          `json:"settings"`
	Teams      [2][]string       `json:"teams"`
	Names      map[string]string `json:"names"`
	Ctrl       map[string]string `json:"ctrl"` // player id → room member (phone) controlling it
	Scores     [2]int            `json:"scores"`
	Phase      string            `json:"phase"`
	Turn       int               `json:"turn"`
	Narrator   [2]int            `json:"narrator"` // rotation index per team
	Deck       []Card            `json:"deck"`
	Pos        int               `json:"pos"`
	PassesUsed int               `json:"passesUsed"`
	TurnPoints int               `json:"turnPoints"`
	EndsAt     *time.Time        `json:"endsAt,omitempty"`
	Log        []LogEntry        `json:"log"`
	Last       *TurnSummary      `json:"last,omitempty"`
}

type game struct{}

func init() { gamekit.Register(gamekit.Wrap[State](game{})) }

func (game) Meta() gamekit.Meta {
	d, _ := json.Marshal(defaults)
	return gamekit.Meta{
		ID:              ID,
		Name:            "Yasaklı Kelime",
		Description:     "Takımına kelimeyi anlat ama yasaklı kelimeleri söyleme! Rakip takım seni izliyor.",
		PlayersHint:     "4–20 oyuncu · 1 telefon da yeter",
		MinPlayers:      1, // per-mode limits are checked in Setup
		MaxPlayers:      20,
		DefaultSettings: d,
	}
}

func parseSettings(raw json.RawMessage) Settings {
	s := defaults
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &s)
	}
	s.TurnSeconds = clamp(s.TurnSeconds, 30, 180)
	s.Rounds = clamp(s.Rounds, 1, 10)
	s.PassLimit = clamp(s.PassLimit, 0, 10)
	if s.Pack == "" {
		s.Pack = defaults.Pack
	}
	if s.Mode != ModeTeams && s.Mode != ModeSingle {
		s.Mode = ModePersonal
	}
	for t := range 2 {
		s.Rosters[t] = cleanRoster(s.Rosters[t])
	}
	return s
}

func cleanRoster(names []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.Join(strings.Fields(n), " ")
		if n == "" || utf8.RuneCountInString(n) > maxNameLen || seen[strings.ToLower(n)] {
			continue
		}
		seen[strings.ToLower(n)] = true
		out = append(out, n)
		if len(out) == maxRoster {
			break
		}
	}
	return out
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func (game) Setup(env gamekit.Env, players []gamekit.Player, raw json.RawMessage) (*State, error) {
	set := parseSettings(raw)
	data, err := env.Content.Load(env.Ctx, set.Pack)
	if err != nil {
		return nil, gamekit.Errf("PACK_NOT_FOUND", "Kelime paketi bulunamadı")
	}
	var pack struct {
		Cards []Card `json:"cards"`
	}
	if err := json.Unmarshal(data, &pack); err != nil || len(pack.Cards) == 0 {
		return nil, gamekit.Errf("PACK_INVALID", "Kelime paketi bozuk")
	}
	env.Rand.Shuffle(len(pack.Cards), func(i, j int) { pack.Cards[i], pack.Cards[j] = pack.Cards[j], pack.Cards[i] })

	s := &State{Settings: set, Names: map[string]string{}, Ctrl: map[string]string{}, Phase: PhaseReady, Deck: pack.Cards}

	if set.Mode == ModePersonal {
		if len(players) < 4 {
			return nil, gamekit.Errf("PLAYER_COUNT",
				"Bu modda en az 4 kişi gerekli. Takım telefonu veya tek telefon modunu deneyebilirsin.")
		}
		order := append([]gamekit.Player(nil), players...)
		env.Rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for i, p := range order {
			s.Teams[i%2] = append(s.Teams[i%2], p.ID)
			s.Names[p.ID] = p.Name
			s.Ctrl[p.ID] = p.ID
		}
		return s, nil
	}

	// Local players (names only), controlled by one or two phones.
	for t := range 2 {
		if len(set.Rosters[t]) < 2 {
			return nil, gamekit.Errf("ROSTER", fmt.Sprintf("Takım %c için en az 2 oyuncu adı gir", 'A'+t))
		}
	}
	devices := [2]string{env.Host, env.Host}
	if set.Mode == ModeTeams {
		var err error
		if devices, err = teamDevices(set.TeamDevices, players, env.Host); err != nil {
			return nil, err
		}
	}
	for t := range 2 {
		for i, name := range set.Rosters[t] {
			id := fmt.Sprintf("t%d-%d", t, i)
			s.Teams[t] = append(s.Teams[t], id)
			s.Names[id] = name
			s.Ctrl[id] = devices[t]
		}
	}
	return s, nil
}

// teamDevices validates the chosen phones, falling back to host (A) and the
// next member (B) when the choice is missing or a chosen member left.
func teamDevices(chosen [2]string, members []gamekit.Player, host string) ([2]string, error) {
	in := map[string]bool{}
	for _, m := range members {
		in[m.ID] = true
	}
	if in[chosen[0]] && in[chosen[1]] && chosen[0] != chosen[1] {
		return chosen, nil
	}
	for _, m := range members {
		if m.ID != host {
			return [2]string{host, m.ID}, nil
		}
	}
	return [2]string{}, gamekit.Errf("NEED_TWO_PHONES", "Bu mod için iki telefonun odada olması gerekiyor")
}

// controls reports whether phone `by` controls any player of team t.
func (s *State) controls(by string, t int) bool {
	for _, p := range s.Teams[t] {
		if s.Ctrl[p] == by {
			return true
		}
	}
	return false
}

func (s *State) team() int          { return s.Turn % 2 }
func (s *State) totalTurns() int    { return s.Settings.Rounds * 2 }
func (s *State) narratorID() string { t := s.team(); return s.Teams[t][s.Narrator[t]%len(s.Teams[t])] }

func (s *State) nextCard(env gamekit.Env) {
	s.Pos++
	if s.Pos >= len(s.Deck) {
		env.Rand.Shuffle(len(s.Deck), func(i, j int) { s.Deck[i], s.Deck[j] = s.Deck[j], s.Deck[i] })
		s.Pos = 0
	}
}

func (s *State) record(env gamekit.Env, result string, delta int) {
	s.Log = append(s.Log, LogEntry{Word: s.Deck[s.Pos].Word, Result: result})
	s.Scores[s.team()] += delta
	s.TurnPoints += delta
	s.nextCard(env)
}

var (
	errNotNarrator = gamekit.Errf("NOT_NARRATOR", "Sıra anlatıcıda")
	errNotActive   = gamekit.Errf("TURN_NOT_ACTIVE", "Tur başlamadı")
)

func (game) Apply(env gamekit.Env, s *State, by gamekit.PlayerID, raw json.RawMessage) error {
	var a struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return gamekit.Errf("BAD_ACTION", "Geçersiz hamle")
	}
	if s.Phase == PhaseActive && s.EndsAt != nil && !env.Now.Before(*s.EndsAt) {
		return gamekit.Errf("TIME_UP", "Süre doldu")
	}
	isNarrator := s.Ctrl[s.narratorID()] == by

	switch a.Type {
	case "start":
		if s.Phase != PhaseReady {
			return gamekit.Errf("BAD_PHASE", "Şu an tur başlatılamaz")
		}
		if !isNarrator {
			return errNotNarrator
		}
		end := env.Now.Add(time.Duration(s.Settings.TurnSeconds) * time.Second)
		s.Phase, s.EndsAt = PhaseActive, &end
		s.Log, s.TurnPoints, s.PassesUsed = nil, 0, 0
	case "skip":
		// Hand the turn to the next teammate without spending it. Allowed for
		// the narrator themself, the host, or anyone if the narrator is offline,
		// so an absent player can never stall the game.
		if s.Phase != PhaseReady {
			return gamekit.Errf("BAD_PHASE", "Sadece tur başlamadan atlanabilir")
		}
		if !isNarrator && by != env.Host && env.Online[s.Ctrl[s.narratorID()]] {
			return gamekit.Errf("NOT_ALLOWED", "Anlatıcıyı sadece oda sahibi atlayabilir")
		}
		s.Narrator[s.team()]++
	case "correct":
		if s.Phase != PhaseActive {
			return errNotActive
		}
		if !isNarrator {
			return errNotNarrator
		}
		s.record(env, "correct", +1)
	case "pass":
		if s.Phase != PhaseActive {
			return errNotActive
		}
		if !isNarrator {
			return errNotNarrator
		}
		if s.PassesUsed >= s.Settings.PassLimit {
			return gamekit.Errf("NO_PASSES", "Pas hakkın bitti")
		}
		s.PassesUsed++
		s.record(env, "pass", 0)
	case "foul":
		if s.Phase != PhaseActive {
			return errNotActive
		}
		if !isNarrator && !s.controls(by, 1-s.team()) {
			return gamekit.Errf("NOT_ALLOWED", "Faulü rakip takım verir")
		}
		s.record(env, "foul", -1)
	default:
		return gamekit.Errf("UNKNOWN_ACTION", "Bilinmeyen hamle")
	}
	return nil
}

func (game) Tick(env gamekit.Env, s *State) error {
	if s.Phase != PhaseActive || s.EndsAt == nil || env.Now.Before(*s.EndsAt) {
		return nil
	}
	t := s.team()
	s.Last = &TurnSummary{Team: t, Narrator: s.narratorID(), Points: s.TurnPoints, Log: s.Log}
	s.Narrator[t]++
	s.Turn++
	s.EndsAt, s.Log, s.TurnPoints = nil, nil, 0
	if s.Turn >= s.totalTurns() {
		s.Phase = PhaseFinished
	} else {
		s.Phase = PhaseReady
	}
	return nil
}

type playerView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type view struct {
	Phase         string          `json:"phase"`
	Teams         [2][]playerView `json:"teams"`
	Scores        [2]int          `json:"scores"`
	Turn          int             `json:"turn"` // 1-based
	TotalTurns    int             `json:"totalTurns"`
	CurrentTeam   int             `json:"currentTeam"`
	Narrator      playerView      `json:"narrator"`
	NarratorPhone string          `json:"narratorPhone"` // room member holding the narrator's phone
	MyTeam        int             `json:"myTeam"`        // -1 spectator
	Role          string          `json:"role"`          // narrator | guesser | watcher | table | spectator
	Mode          string          `json:"mode"`
	Card          *Card           `json:"card,omitempty"`
	EndsAt        *time.Time      `json:"endsAt,omitempty"`
	PassesLeft    int             `json:"passesLeft"`
	TurnPoints    int             `json:"turnPoints"`
	Log           []LogEntry      `json:"log"`
	Last          *TurnSummary    `json:"last,omitempty"`
	Winner        *int            `json:"winner,omitempty"` // -1 draw
	Settings      Settings        `json:"settings"`
}

func (game) View(s *State, viewer gamekit.PlayerID) any {
	v := view{
		Phase: s.Phase, Scores: s.Scores, Turn: min(s.Turn+1, s.totalTurns()), TotalTurns: s.totalTurns(),
		CurrentTeam: s.team(), MyTeam: -1, Mode: s.Settings.Mode, EndsAt: s.EndsAt,
		PassesLeft: s.Settings.PassLimit - s.PassesUsed, TurnPoints: s.TurnPoints,
		Log: s.Log, Last: s.Last, Settings: s.Settings,
	}
	for t := range 2 {
		for _, id := range s.Teams[t] {
			v.Teams[t] = append(v.Teams[t], playerView{id, s.Names[id]})
		}
	}
	nid := s.narratorID()
	v.Narrator = playerView{nid, s.Names[nid]}
	v.NarratorPhone = s.Ctrl[nid]
	// Roles are per phone: a phone may control one player, a whole team, or
	// everyone (single-phone mode).
	cur := s.team()
	ownCur, ownOpp := s.controls(viewer, cur), s.controls(viewer, 1-cur)
	switch {
	case ownCur && !ownOpp:
		v.MyTeam = cur
	case ownOpp && !ownCur:
		v.MyTeam = 1 - cur
	}
	switch {
	case ownCur && ownOpp:
		v.Role = "table" // one phone for everyone: card + all buttons
	case s.Ctrl[nid] == viewer:
		v.Role = "narrator"
	case ownCur:
		v.Role = "guesser"
	case ownOpp:
		v.Role = "watcher"
	default:
		v.Role = "spectator"
	}
	// The card is hidden from the narrator's teammates (they are guessing).
	if s.Phase == PhaseActive && v.Role != "guesser" {
		c := s.Deck[s.Pos]
		v.Card = &c
	}
	if s.Phase == PhaseFinished {
		w := -1
		switch {
		case s.Scores[0] > s.Scores[1]:
			w = 0
		case s.Scores[1] > s.Scores[0]:
			w = 1
		}
		v.Winner = &w
	}
	return v
}

func (game) Status(s *State) gamekit.Status {
	st := gamekit.Status{}
	if s.Phase == PhaseActive {
		st.Deadline = s.EndsAt
	}
	if s.Phase == PhaseFinished {
		st.Finished = true
		res := &gamekit.Result{Summary: "Berabere"}
		if s.Scores[0] != s.Scores[1] {
			w := 0
			if s.Scores[1] > s.Scores[0] {
				w = 1
			}
			res.Winners = s.Teams[w]
			res.Summary = "Takım " + string(rune('A'+w)) + " kazandı"
		}
		st.Result = res
	}
	return st
}
