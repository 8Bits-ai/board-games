package blackflag

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"partygames/gamekit"
)

// Through the type-erased wrapper (as the server does), the card logged as
// enacted must be the one that moves the track.
func TestProbeEnactMatchesTrack(t *testing.T) {
	g := gamekit.Wrap[State](game{})
	portsEnacted, flagsEnacted := 0, 0
	for seed := uint64(1); seed <= 150; seed++ {
		e := env(seed)
		e.Host = "p0"
		raw, err := g.Setup(e, players(7), json.RawMessage(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewPCG(seed, 7))
		for step := 0; step < 400; step++ {
			var s State
			_ = json.Unmarshal(raw, &s)
			if s.Phase == PhaseOver {
				break
			}
			for _, id := range s.Seats {
				e.Online[id] = true
			}
			by, a := "p0", map[string]any{}
			switch s.Phase {
			case PhaseReveal:
				a["type"] = "begin"
			case PhaseNominate:
				by, a = s.Captain, map[string]any{"type": "nominate", "target": s.eligible()[0]}
			case PhaseVoteReady:
				a["type"] = "open_vote"
			case PhaseVote:
				a = map[string]any{"type": "close_vote"}
				for _, id := range s.voters() {
					if _, ok := s.Votes[id]; !ok {
						by, a = id, map[string]any{"type": "vote", "yes": r.IntN(4) > 0}
						break
					}
				}
			case PhaseCaptain:
				by, a = s.Captain, map[string]any{"type": "discard", "index": r.IntN(3)}
			case PhaseHelm:
				by, a = s.Nominee, map[string]any{"type": "play", "index": r.IntN(2)}
			case PhasePower:
				tg := ""
				for _, id := range s.Seats {
					if s.alive(id) && id != s.Captain {
						tg = id
					}
				}
				by, a = s.Captain, map[string]any{"type": "power", "target": tg}
			}
			var hand []string
			if s.Phase == PhaseHelm {
				hand = append(hand, s.Hand...)
			}
			b, _ := json.Marshal(a)
			e.Rand = rand.New(rand.NewPCG(seed, uint64(step)))
			next, err := g.Apply(e, raw, by, b)
			if err != nil {
				t.Fatalf("seed %d step %d %s %v: %v", seed, step, s.Phase, a, err)
			}
			var n State
			_ = json.Unmarshal(next, &n)
			if n.Ports != s.Ports || n.Flags != s.Flags {
				last := n.Events[len(n.Events)-1]
				for i := len(n.Events) - 1; i >= 0; i-- {
					if k := n.Events[i].Kind; k == "enact" || k == "dutchman" {
						last = n.Events[i]
						break
					}
				}
				wantPort := last.Card == CardPort
				if wantPort != (n.Ports == s.Ports+1) {
					t.Fatalf("seed %d: logged %s but ports %d→%d flags %d→%d", seed, last.Card, s.Ports, n.Ports, s.Flags, n.Flags)
				}
				if hand != nil && last.Kind == "enact" && hand[a["index"].(int)] != last.Card {
					t.Fatalf("seed %d: hand %v index %v but enacted %s", seed, hand, a["index"], last.Card)
				}
				if wantPort {
					portsEnacted++
				} else {
					flagsEnacted++
				}
			}
			raw = next
		}
	}
	t.Logf("enacted: %d liman, %d açık deniz", portsEnacted, flagsEnacted)
}
