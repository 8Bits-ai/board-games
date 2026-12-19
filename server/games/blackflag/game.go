// Package blackflag ("Kara Bayrak") is a hidden-role game set on a pirate
// ship. The Miço crew tries to reach Treasure Island; the Korsan (pirate)
// faction secretly works to put Karasakal at the helm and turn the ship into
// a pirate ship.
//
// Each round the rotating Captain nominates a Helmsman, everyone votes
// "Yo-ho!" or "Hayır!", and an elected pair sets the ship's course with route
// cards. Original rules of this game:
//   - The captain's discard stays secret: only the captain knows it, so
//     both captain and helmsman can bluff about what they were dealt.
//   - Storm counter: 3 rejected crews in a row → the Flying Dutchman appears
//     and the top route card is played automatically.
//   - Shackles: a power that bars a player from the next vote and nomination.
//   - Mutineers know each other and Karasakal. Karasakal knows them back
//     only in small games (5–6 players); from 7 players on he plays blind.
//
// A moderator (the room host, playing or not) runs the table. Two settings
// let groups keep the analogue feel: votes can be digital (moderator opens and
// closes a secret phone vote) or at the table (moderator records the result),
// and the pirates' recognition can be a one-time on-screen reveal or the
// classic "everyone close your eyes" ritual led by the moderator.
package blackflag

import (
	"encoding/json"
	"slices"

	"partygames/gamekit"
)

const ID = "kara-bayrak"

const (
	RoleLoyal     = "mico"
	RoleMutineer  = "korsan"
	RoleKarasakal = "karasakal"

	// KarasakalKnowsMax is the largest table where Karasakal learns his pirates.
	KarasakalKnowsMax = 6

	TeamCrew = "micolar"
	TeamFlag = "korsanlar"

	CardPort = "liman"
	CardFlag = "acik-deniz"

	PhaseReveal    = "reveal"     // roles handed out; pirates recognise each other
	PhaseNominate  = "nominate"   // captain picks a helmsman on screen
	PhaseVoteReady = "vote_ready" // table discusses; captain may still change the nominee until the moderator locks it
	PhaseVote      = "vote"       // digital vote: players vote, moderator closes it
	PhaseTableVote = "table_vote" // vote at the table: moderator records the result
	PhaseCaptain   = "captain"    // captain discards 1 of 3 (secretly)
	PhaseHelm      = "helm"       // helmsman plays 1 of 2
	PhasePower     = "power"
	PhaseOver      = "over"

	PowerSpyglass = "durbun" // look at the top 3 route cards
	PowerSearch   = "sandik" // see one player's team
	PowerShackle  = "pranga" // player can't vote or be nominated next round
	PowerPlank    = "tahta"  // walk the plank (eliminate)

	PortsToWin      = 5
	FlagsToWin      = 6
	KarasakalDanger = 3 // flags played after which an elected Karasakal wins
	StormLimit      = 3
	portCards       = 7
	flagCards       = 10
)

const (
	ModeDigital = "digital"
	ModeTable   = "table"
)

type Settings struct {
	Vote           string `json:"vote"`           // digital | table
	Reveal         string `json:"reveal"`         // digital | table
	ModeratorPlays bool   `json:"moderatorPlays"` // false → host only moderates
	// SeatOrder is the table's seating order set in the lobby; the captaincy
	// rotates in this order. Members missing from it follow in join order.
	SeatOrder []string `json:"seatOrder,omitempty"`
}

var defaultSettings = Settings{Vote: ModeDigital, Reveal: ModeDigital, ModeratorPlays: true}

func parseSettings(raw json.RawMessage) Settings {
	s := defaultSettings
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &s)
	}
	if s.Vote != ModeTable {
		s.Vote = ModeDigital
	}
	if s.Reveal != ModeTable {
		s.Reveal = ModeDigital
	}
	return s
}

// powers returns the power unlocked when the Nth flag card is played
// (index N-1). The last slot is always empty: that flag wins the game.
func powers(players int) [FlagsToWin]string {
	switch {
	case players <= 6:
		return [FlagsToWin]string{"", PowerSpyglass, PowerShackle, PowerPlank, PowerPlank, ""}
	case players <= 8:
		return [FlagsToWin]string{"", PowerSearch, PowerShackle, PowerPlank, PowerPlank, ""}
	default:
		return [FlagsToWin]string{PowerSearch, PowerSpyglass, PowerShackle, PowerPlank, PowerPlank, ""}
	}
}

// roleCounts → mutineers (Karasakal excluded) for a player count.
func mutineers(players int) int {
	switch {
	case players <= 6:
		return 1
	case players <= 8:
		return 2
	default:
		return 3
	}
}

type Event struct {
	Kind   string `json:"kind"` // nominate | vote | discard | enact | dutchman | power | plank | skip
	Actor  string `json:"actor,omitempty"`
	Target string `json:"target,omitempty"`
	Card   string `json:"card,omitempty"`
	Power  string `json:"power,omitempty"`
	Yes    int    `json:"yes,omitempty"`
	No     int    `json:"no,omitempty"`
	Passed bool   `json:"passed,omitempty"`
	Table  bool   `json:"table,omitempty"`
}

type VoteResult struct {
	Captain string          `json:"captain"`
	Nominee string          `json:"nominee"`
	Votes   map[string]bool `json:"votes"`
	Passed  bool            `json:"passed"`
	Table   bool            `json:"table,omitempty"` // decided at the table
	No      int             `json:"no"`              // VoteNo of this vote
	Yes     int             `json:"yesCount"`
	Nays    int             `json:"noCount"`
}

type Inspection struct {
	Target string `json:"target"`
	Team   string `json:"team"`
}

type State struct {
	Settings      Settings                `json:"settings"`
	Acks          map[string]bool         `json:"acks"` // saw their role (digital reveal hides allies after)
	Seats         []string                `json:"seats"`
	Names         map[string]string       `json:"names"`
	Roles         map[string]string       `json:"roles"`
	Dead          map[string]bool         `json:"dead"`
	Phase         string                  `json:"phase"`
	Round         int                     `json:"round"`
	Captain       string                  `json:"captain"`
	Nominee       string                  `json:"nominee"`
	PrevHelm      string                  `json:"prevHelm"`    // last elected helmsman can't be nominated
	PrevCaptain   string                  `json:"prevCaptain"` // nor the last elected captain (>5 alive)
	Votes         map[string]bool         `json:"votes"`
	VoteNo        int                     `json:"voteNo"` // resolved votes so far (UI shows each result once)
	LastVote      *VoteResult             `json:"lastVote,omitempty"`
	Deck          []string                `json:"deck"`
	Discard       []string                `json:"discard"`
	Hand          []string                `json:"hand"`
	Ports         int                     `json:"ports"`
	Flags         int                     `json:"flags"`
	Storm         int                     `json:"storm"`
	Power         string                  `json:"power"`
	Peek          []string                `json:"peek"`
	Shackled      string                  `json:"shackled"`
	ShackledRound int                     `json:"shackledRound"`
	Inspections   map[string][]Inspection `json:"inspections"`
	Heat          map[string]float64      `json:"heat,omitempty"`  // recent time on the pirate side (see dealRoles)
	KHeat         map[string]float64      `json:"kheat,omitempty"` // recent time as Karasakal
	Events        []Event                 `json:"events"`
	EventNo       int                     `json:"eventNo"` // total events ever logged (Events keeps the last 40)
	Winner        string                  `json:"winner"`
	WinReason     string                  `json:"winReason"` // ports | flags | karasakal_helm | karasakal_plank
}

type game struct{}

func init() { gamekit.Register(gamekit.Wrap[State](game{})) }

func (game) Meta() gamekit.Meta {
	return gamekit.Meta{
		ID:   ID,
		Name: "Kara Bayrak",
		Description: "Gemide korsanlar var! Miçolar Hazine Adası'na ulaşmaya çalışırken " +
			"korsanlar gizlice Karasakal'ı dümene geçirip gemiyi korsan gemisine çevirmeye uğraşıyor.",
		PlayersHint:     "5–10 oyuncu · herkes kendi telefonuyla",
		MinPlayers:      5,
		MaxPlayers:      11, // 10 players + a non-playing moderator
		DefaultSettings: mustJSON(defaultSettings),
	}
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func (game) Setup(env gamekit.Env, members []gamekit.Player, raw json.RawMessage) (*State, error) {
	set := parseSettings(raw)
	players := members
	if !set.ModeratorPlays {
		players = nil
		for _, m := range members {
			if m.ID != env.Host {
				players = append(players, m)
			}
		}
	}
	n := len(players)
	if n < 5 || n > 10 {
		msg := "Kara Bayrak 5–10 oyuncuyla oynanır"
		if !set.ModeratorPlays {
			msg += " (moderatör hariç)"
		}
		return nil, gamekit.Errf("PLAYER_COUNT", msg)
	}
	s := &State{
		Settings: set, Acks: map[string]bool{},
		Names: map[string]string{}, Roles: map[string]string{}, Dead: map[string]bool{},
		Inspections: map[string][]Inspection{}, Phase: PhaseReveal, Round: 1,
	}
	for _, p := range players {
		s.Seats = append(s.Seats, p.ID)
		s.Names[p.ID] = p.Name
	}
	// Seats follow the table order from the lobby (not shuffled): the
	// captaincy goes round the real table. Roles and first captain are random.
	pos := map[string]int{}
	for i, id := range set.SeatOrder {
		if _, dup := pos[id]; !dup {
			pos[id] = i
		}
	}
	rank := func(id string) int {
		if i, ok := pos[id]; ok {
			return i
		}
		return len(set.SeatOrder)
	}
	slices.SortStableFunc(s.Seats, func(a, b string) int { return rank(a) - rank(b) })

	s.Heat, s.KHeat = carryHeat(env.Prev)
	s.dealRoles(env)

	for range portCards {
		s.Deck = append(s.Deck, CardPort)
	}
	for range flagCards {
		s.Deck = append(s.Deck, CardFlag)
	}
	env.Rand.Shuffle(len(s.Deck), func(i, j int) { s.Deck[i], s.Deck[j] = s.Deck[j], s.Deck[i] })
	s.Captain = s.Seats[env.Rand.IntN(n)]
	return s, nil
}

// Fair deal: roles stay random, but players who were on the pirate side in
// the last games are less likely to land there again. Heat halves every
// game, so it fades; nobody is ever excluded (no rule players could read).
// With 5 players, last game's Karasakal is Karasakal again ~12% of the time
// instead of 20%.
const heatDecay = 0.5

func carryHeat(prev json.RawMessage) (heat, kheat map[string]float64) {
	heat, kheat = map[string]float64{}, map[string]float64{}
	var p State
	if len(prev) == 0 || json.Unmarshal(prev, &p) != nil {
		return
	}
	for id, h := range p.Heat {
		heat[id] = h * heatDecay
	}
	for id, h := range p.KHeat {
		kheat[id] = h * heatDecay
	}
	for id, r := range p.Roles {
		if r != RoleLoyal {
			heat[id]++
		}
		if r == RoleKarasakal {
			kheat[id]++
		}
	}
	return
}

func (s *State) dealRoles(env gamekit.Env) {
	free := slices.Clone(s.Seats)
	pick := func(weight func(id string) float64) string {
		total := 0.0
		for _, id := range free {
			total += weight(id)
		}
		x := env.Rand.Float64() * total
		i := len(free) - 1
		for k, id := range free {
			if x -= weight(id); x < 0 {
				i = k
				break
			}
		}
		id := free[i]
		free = slices.Delete(free, i, i+1)
		return id
	}
	s.Roles[pick(func(id string) float64 { return 1 / (1 + s.Heat[id] + s.KHeat[id]) })] = RoleKarasakal
	for range mutineers(len(s.Seats)) {
		s.Roles[pick(func(id string) float64 { return 1 / (1 + s.Heat[id]) })] = RoleMutineer
	}
	for _, id := range free {
		s.Roles[id] = RoleLoyal
	}
}

// ---------- helpers ----------

func teamOf(role string) string {
	if role == RoleLoyal {
		return TeamCrew
	}
	return TeamFlag
}

func (s *State) alive(id string) bool {
	_, in := s.Roles[id]
	return in && !s.Dead[id]
}

func (s *State) shackled(id string) bool { return s.Shackled == id && s.ShackledRound == s.Round }

func (s *State) canVote(id string) bool { return s.alive(id) && !s.shackled(id) }

func (s *State) voters() []string {
	var out []string
	for _, id := range s.Seats {
		if s.canVote(id) {
			out = append(out, id)
		}
	}
	return out
}

// eligible lists who the captain may nominate. Term limits and shackles are
// relaxed if they would leave nobody.
func (s *State) eligible() []string {
	// The last captain and helmsman are both barred at every table size, so two
	// players can't hand the ship back and forth (A→B, then B→A). If that
	// leaves nobody, pick() relaxes below.
	prevCap := s.PrevCaptain
	pick := func(strict bool) []string {
		var out []string
		for _, id := range s.Seats {
			if !s.alive(id) || id == s.Captain {
				continue
			}
			if strict && (id == s.PrevHelm || id == prevCap || s.shackled(id)) {
				continue
			}
			out = append(out, id)
		}
		return out
	}
	if e := pick(true); len(e) > 0 {
		return e
	}
	return pick(false)
}

func (s *State) log(e Event) {
	s.EventNo++
	s.Events = append(s.Events, e)
	if len(s.Events) > 40 {
		s.Events = s.Events[len(s.Events)-40:]
	}
}

func (s *State) refill(env gamekit.Env, n int) {
	if len(s.Deck) >= n {
		return
	}
	s.Deck = append(s.Deck, s.Discard...)
	s.Discard = nil
	env.Rand.Shuffle(len(s.Deck), func(i, j int) { s.Deck[i], s.Deck[j] = s.Deck[j], s.Deck[i] })
}

func (s *State) draw(env gamekit.Env, n int) []string {
	s.refill(env, n)
	out := append([]string(nil), s.Deck[:n]...)
	s.Deck = s.Deck[n:]
	return out
}

func (s *State) win(team, reason string) {
	s.Winner, s.WinReason, s.Phase = team, reason, PhaseOver
	s.Hand, s.Peek, s.Power = nil, nil, ""
}

// nextAfter is the next living player after id in seat order.
func (s *State) nextAfter(id string) string {
	i := slices.Index(s.Seats, id)
	for k := 1; k <= len(s.Seats); k++ {
		if next := s.Seats[(i+k)%len(s.Seats)]; s.alive(next) {
			return next
		}
	}
	return id
}

func (s *State) nextRound() {
	s.Round++
	s.Captain = s.nextAfter(s.Captain)
	s.Nominee, s.Votes, s.Hand, s.Peek, s.Power = "", nil, nil, nil, ""
	s.Phase = PhaseNominate
}

// ---------- actions ----------

type action struct {
	Type   string `json:"type"`
	Target string `json:"target"`
	Yes    bool   `json:"yes"`
	Index  int    `json:"index"`
}

var (
	errPhase    = gamekit.Errf("BAD_PHASE", "Şu an bunu yapamazsın")
	errCaptain  = gamekit.Errf("NOT_CAPTAIN", "Bunu sadece kaptan yapabilir")
	errTarget   = gamekit.Errf("BAD_TARGET", "Bu oyuncu seçilemez")
	errNotReady = gamekit.Errf("NOT_STALLED", "Beklenen oyuncu bağlı, onu bekleyin")
	errMod      = gamekit.Errf("NOT_MODERATOR", "Bunu moderatör yapar")
)

func (game) Apply(env gamekit.Env, s *State, by gamekit.PlayerID, raw json.RawMessage) error {
	var a action
	if err := json.Unmarshal(raw, &a); err != nil {
		return gamekit.Errf("BAD_ACTION", "Geçersiz hamle")
	}
	if s.Phase == PhaseOver {
		return errPhase
	}
	isMod := by == env.Host
	switch a.Type {
	case "ack": // "I've seen my role"
		if _, in := s.Roles[by]; !in || s.Phase != PhaseReveal {
			return errPhase
		}
		s.Acks[by] = true
	case "begin": // moderator ends the reveal (after the eyes-closed ritual)
		if !isMod {
			return errMod
		}
		if s.Phase != PhaseReveal {
			return errPhase
		}
		s.Phase = PhaseNominate
	case "open_vote":
		if !isMod {
			return errMod
		}
		if s.Phase != PhaseVoteReady {
			return errPhase
		}
		if s.Settings.Vote == ModeTable {
			s.Phase = PhaseTableVote
		} else {
			s.Votes = map[string]bool{}
			s.Phase = PhaseVote
		}
	case "close_vote":
		if !isMod {
			return errMod
		}
		if s.Phase != PhaseVote {
			return errPhase
		}
		if len(s.Votes) == 0 {
			return gamekit.Errf("NO_VOTES", "Henüz kimse oy vermedi")
		}
		yes, no := 0, 0
		for _, v := range s.Votes { // missing votes abstain
			if v {
				yes++
			} else {
				no++
			}
		}
		s.resolveVote(env, yes > no, yes, no)
	case "table_result":
		if !isMod {
			return errMod
		}
		if s.Phase != PhaseTableVote {
			return errPhase
		}
		s.resolveVote(env, a.Yes, 0, 0)
	case "nominate": // also allowed while the table discusses: the nominee is locked when the vote opens
		if s.Phase != PhaseNominate && s.Phase != PhaseVoteReady {
			return errPhase
		}
		if by != s.Captain {
			return errCaptain
		}
		if !slices.Contains(s.eligible(), a.Target) {
			return errTarget
		}
		s.nominate(a.Target)
	case "vote":
		if s.Phase != PhaseVote {
			return errPhase
		}
		if !s.canVote(by) {
			return gamekit.Errf("CANT_VOTE", "Bu oylamada oy veremezsin")
		}
		if _, done := s.Votes[by]; done {
			return gamekit.Errf("ALREADY_VOTED", "Oyunu zaten verdin")
		}
		s.Votes[by] = a.Yes
	case "discard":
		if s.Phase != PhaseCaptain {
			return errPhase
		}
		if by != s.Captain {
			return errCaptain
		}
		if a.Index < 0 || a.Index >= len(s.Hand) {
			return errTarget
		}
		s.discard(a.Index)
	case "play":
		if s.Phase != PhaseHelm {
			return errPhase
		}
		if by != s.Nominee {
			return gamekit.Errf("NOT_HELM", "Bunu sadece dümenci yapabilir")
		}
		if a.Index < 0 || a.Index >= len(s.Hand) {
			return errTarget
		}
		s.play(env, a.Index)
	case "power":
		if s.Phase != PhasePower {
			return errPhase
		}
		if by != s.Captain {
			return errCaptain
		}
		return s.usePower(a.Target)
	case "advance":
		return s.advance(env, by)
	default:
		return gamekit.Errf("UNKNOWN_ACTION", "Bilinmeyen hamle")
	}
	return nil
}

func (s *State) nominate(target string) {
	if s.Phase == PhaseVoteReady && s.Nominee == target {
		return
	}
	s.Nominee = target
	s.Votes = nil
	s.Phase = PhaseVoteReady
	s.log(Event{Kind: "nominate", Actor: s.Captain, Target: target})
}

// resolveVote applies a vote outcome. For table votes yes/no are 0 and the
// individual votes are unknown to the app.
func (s *State) resolveVote(env gamekit.Env, passed bool, yes, no int) {
	s.VoteNo++
	s.LastVote = &VoteResult{Captain: s.Captain, Nominee: s.Nominee, Votes: s.Votes, Passed: passed, Table: s.Votes == nil,
		No: s.VoteNo, Yes: yes, Nays: no}
	s.log(Event{Kind: "vote", Actor: s.Captain, Target: s.Nominee, Yes: yes, No: no, Passed: passed, Table: s.Votes == nil})

	if passed {
		if s.Flags >= KarasakalDanger && s.Roles[s.Nominee] == RoleKarasakal {
			s.win(TeamFlag, "karasakal_helm")
			return
		}
		s.Storm = 0
		s.PrevHelm, s.PrevCaptain = s.Nominee, s.Captain
		s.Hand = s.draw(env, 3)
		s.Phase = PhaseCaptain
		return
	}
	s.Storm++
	if s.Storm >= StormLimit {
		// The Flying Dutchman appears: the ship drifts on the top card.
		card := s.draw(env, 1)[0]
		s.Storm = 0
		s.PrevHelm, s.PrevCaptain = "", ""
		s.log(Event{Kind: "dutchman", Card: card})
		s.enact(env, card, false)
		return
	}
	s.nextRound()
}

func (s *State) discard(i int) {
	card := s.Hand[i]
	s.Discard = append(s.Discard, card)
	s.Hand = append(s.Hand[:i:i], s.Hand[i+1:]...)
	s.Phase = PhaseHelm
	s.log(Event{Kind: "discard", Actor: s.Captain}) // card stays secret
}

func (s *State) play(env gamekit.Env, i int) {
	card := s.Hand[i]
	for k, c := range s.Hand {
		if k != i {
			s.Discard = append(s.Discard, c)
		}
	}
	s.Hand = nil
	s.log(Event{Kind: "enact", Actor: s.Nominee, Card: card})
	s.enact(env, card, true)
}

// enact puts a route card on the board. Powers only trigger for cards played
// by an elected crew, not for the Flying Dutchman's drift.
func (s *State) enact(env gamekit.Env, card string, withPower bool) {
	if card == CardPort {
		s.Ports++
	} else {
		s.Flags++
	}
	switch {
	case s.Ports >= PortsToWin:
		s.win(TeamCrew, "ports")
		return
	case s.Flags >= FlagsToWin:
		s.win(TeamFlag, "flags")
		return
	}
	if withPower && card == CardFlag {
		if p := powers(len(s.Seats))[s.Flags-1]; p != "" {
			s.Power = p
			s.Phase = PhasePower
			if p == PowerSpyglass {
				s.refill(env, 3)
				s.Peek = append([]string(nil), s.Deck[:3]...)
			}
			return
		}
	}
	s.nextRound()
}

func (s *State) usePower(target string) error {
	if s.Power == PowerSpyglass {
		s.log(Event{Kind: "power", Actor: s.Captain, Power: s.Power})
		s.nextRound()
		return nil
	}
	if !s.alive(target) || target == s.Captain {
		return errTarget
	}
	s.log(Event{Kind: "power", Actor: s.Captain, Target: target, Power: s.Power})
	switch s.Power {
	case PowerSearch:
		s.Inspections[s.Captain] = append(s.Inspections[s.Captain], Inspection{target, teamOf(s.Roles[target])})
	case PowerShackle:
		s.Shackled, s.ShackledRound = target, s.Round+1
	case PowerPlank:
		s.Dead[target] = true
		if s.Roles[target] == RoleKarasakal {
			s.win(TeamCrew, "karasakal_plank")
			return nil
		}
	}
	s.nextRound()
	return nil
}

// advance lets anyone move the game on when the player(s) it waits for are
// offline, so an absent phone can never stall the table.
func (s *State) advance(env gamekit.Env, by string) error {
	if _, in := s.Roles[by]; !in && by != env.Host {
		return gamekit.Errf("NOT_PLAYER", "Oyunda değilsin")
	}
	off := func(id string) bool { return !env.Online[id] }
	switch s.Phase {
	case PhaseNominate:
		if !off(s.Captain) {
			return errNotReady
		}
		s.log(Event{Kind: "skip", Actor: s.Captain})
		s.nextRound()
	case PhaseCaptain:
		if !off(s.Captain) {
			return errNotReady
		}
		s.discard(env.Rand.IntN(len(s.Hand)))
	case PhaseHelm:
		if !off(s.Nominee) {
			return errNotReady
		}
		s.play(env, env.Rand.IntN(len(s.Hand)))
	case PhasePower:
		if !off(s.Captain) {
			return errNotReady
		}
		s.log(Event{Kind: "skip", Actor: s.Captain, Power: s.Power})
		s.nextRound()
	default:
		return errPhase
	}
	return nil
}

func (game) Tick(gamekit.Env, *State) error { return nil }

// ---------- views ----------

type playerView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Alive    bool   `json:"alive"`
	Shackled bool   `json:"shackled"`
	Voted    bool   `json:"voted"`
	Role     string `json:"role,omitempty"` // only when the viewer may know it
}

type view struct {
	Settings       Settings           `json:"settings"`
	Acked          bool               `json:"acked"`
	AckCount       int                `json:"ackCount"`
	PlayerCount    int                `json:"playerCount"`
	VotesCast      int                `json:"votesCast"`
	Phase          string             `json:"phase"`
	Round          int                `json:"round"`
	Captain        string             `json:"captain"`
	Nominee        string             `json:"nominee"`
	PrevHelm       string             `json:"prevHelm"`
	Me             playerView         `json:"me"`
	MyRole         string             `json:"myRole"` // "" for spectators
	Players        []playerView       `json:"players"`
	Eligible       []string           `json:"eligible,omitempty"`
	MyVote         *bool              `json:"myVote,omitempty"`
	LastVote       *VoteResult        `json:"lastVote,omitempty"`
	Hand           []string           `json:"hand,omitempty"`
	Ports          int                `json:"ports"`
	Flags          int                `json:"flags"`
	Storm          int                `json:"storm"`
	Track          [FlagsToWin]string `json:"track"`
	DeckCount      int                `json:"deckCount"`
	DiscardCount   int                `json:"discardCount"`
	Power          string             `json:"power,omitempty"`
	Peek           []string           `json:"peek,omitempty"`
	Inspections    []Inspection       `json:"inspections,omitempty"`
	Events         []Event            `json:"events"`
	EventNo        int                `json:"eventNo"`
	Winner         string             `json:"winner,omitempty"`
	WinReason      string             `json:"winReason,omitempty"`
	KarasakalKnows bool               `json:"karasakalKnows"` // 5–6 players: Karasakal knows his pirates
	NextCaptain    string             `json:"nextCaptain"`    // draws the next hand if this crew is passed
	Danger         bool               `json:"danger"`         // electing Karasakal now wins for the Black Flag
}

func (s *State) karasakalKnows() bool { return len(s.Seats) <= KarasakalKnowsMax }

func (game) View(s *State, viewer gamekit.PlayerID) any {
	myRole := s.Roles[viewer]
	over := s.Phase == PhaseOver
	// Pirates see each other and Karasakal only during a digital reveal,
	// once: after "ack" it disappears. Karasakal sees them too in 5–6 player
	// games (see KarasakalKnowsMax). With the
	// table reveal the moderator runs the eyes-closed ritual instead.
	knows := func(id string) bool {
		if over || id == viewer {
			return true
		}
		seer := myRole == RoleMutineer || (myRole == RoleKarasakal && s.karasakalKnows())
		return seer && s.Roles[id] != RoleLoyal &&
			s.Settings.Reveal == ModeDigital && s.Phase == PhaseReveal && !s.Acks[viewer]
	}
	v := view{
		Phase: s.Phase, Round: s.Round, Captain: s.Captain, Nominee: s.Nominee, PrevHelm: s.PrevHelm,
		MyRole: myRole, LastVote: s.LastVote,
		Ports: s.Ports, Flags: s.Flags, Storm: s.Storm, Track: powers(len(s.Seats)),
		DeckCount: len(s.Deck), DiscardCount: len(s.Discard), Power: s.Power, Events: s.Events,
		Winner: s.Winner, WinReason: s.WinReason, Inspections: s.Inspections[viewer],
		Danger:   s.Flags >= KarasakalDanger,
		Settings: s.Settings, Acked: s.Acks[viewer], AckCount: len(s.Acks), PlayerCount: len(s.Seats),
		VotesCast: len(s.Votes), EventNo: s.EventNo, NextCaptain: s.nextAfter(s.Captain), KarasakalKnows: s.karasakalKnows(),
	}
	for _, id := range s.Seats {
		_, voted := s.Votes[id]
		p := playerView{ID: id, Name: s.Names[id], Alive: s.alive(id), Shackled: s.shackled(id), Voted: voted}
		if knows(id) {
			p.Role = s.Roles[id]
		}
		v.Players = append(v.Players, p)
		if id == viewer {
			v.Me = p
		}
	}
	if s.Phase == PhaseVote {
		if mine, ok := s.Votes[viewer]; ok {
			v.MyVote = &mine
		}
	}
	switch {
	case s.Phase == PhaseNominate && viewer == s.Captain:
		v.Eligible = s.eligible()
	case s.Phase == PhaseCaptain && viewer == s.Captain, s.Phase == PhaseHelm && viewer == s.Nominee:
		v.Hand = s.Hand
	case s.Phase == PhasePower && viewer == s.Captain:
		v.Peek = s.Peek
	}
	return v
}

func (game) Status(s *State) gamekit.Status {
	if s.Phase != PhaseOver {
		return gamekit.Status{}
	}
	res := &gamekit.Result{Summary: s.WinReason}
	for _, id := range s.Seats {
		if teamOf(s.Roles[id]) == s.Winner {
			res.Winners = append(res.Winners, id)
		}
	}
	return gamekit.Status{Finished: true, Result: res}
}
