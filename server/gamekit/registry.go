package gamekit

import (
	"fmt"
	"sort"
	"sync"
)

// Registry holds the compiled-in games. Games register themselves from
// init(), like database/sql drivers; adding a game = new package + one
// import line in games/all.
type Registry struct {
	mu    sync.RWMutex
	games map[string]Game
}

func NewRegistry() *Registry { return &Registry{games: map[string]Game{}} }

func (r *Registry) Register(g Game) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := g.Meta().ID
	if _, dup := r.games[id]; dup {
		panic(fmt.Sprintf("gamekit: game %q registered twice", id))
	}
	r.games[id] = g
}

func (r *Registry) Get(id string) (Game, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.games[id]
	return g, ok
}

func (r *Registry) List() []Meta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Meta, 0, len(r.games))
	for _, g := range r.games {
		out = append(out, g.Meta())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Default is the process-wide registry used by game packages' init().
var Default = NewRegistry()

func Register(g Game) { Default.Register(g) }
