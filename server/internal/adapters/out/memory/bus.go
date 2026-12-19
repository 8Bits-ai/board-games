package memory

import (
	"context"
	"sync"
)

// Bus is a single-process EventBus. Each subscriber channel has a buffer of
// one, so bursts of changes coalesce into a single "re-render" signal.
type Bus struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

func NewBus() *Bus { return &Bus{subs: map[string]map[chan struct{}]struct{}{}} }

func (b *Bus) Publish(_ context.Context, code string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs[code] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	return nil
}

func (b *Bus) Subscribe(code string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	if b.subs[code] == nil {
		b.subs[code] = map[chan struct{}]struct{}{}
	}
	b.subs[code][ch] = struct{}{}
	b.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			b.mu.Lock()
			delete(b.subs[code], ch)
			if len(b.subs[code]) == 0 {
				delete(b.subs, code)
			}
			b.mu.Unlock()
		})
	}
}
