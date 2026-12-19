package memory

import (
	"sync"
	"time"
)

// Scheduler fires handler(code) at the given time using in-process timers.
// A distributed version (e.g. Redis sorted set + claim) can replace it.
type Scheduler struct {
	mu      sync.Mutex
	timers  map[string]*time.Timer
	at      map[string]time.Time
	handler func(code string)
}

func NewScheduler(handler func(code string)) *Scheduler {
	return &Scheduler{timers: map[string]*time.Timer{}, at: map[string]time.Time{}, handler: handler}
}

func (s *Scheduler) Schedule(code string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.at[code]; ok && prev.Equal(at) {
		return
	}
	if t, ok := s.timers[code]; ok {
		t.Stop()
	}
	s.at[code] = at
	s.timers[code] = time.AfterFunc(time.Until(at), func() {
		s.mu.Lock()
		if cur, ok := s.at[code]; !ok || !cur.Equal(at) {
			s.mu.Unlock()
			return
		}
		delete(s.at, code)
		delete(s.timers, code)
		s.mu.Unlock()
		s.handler(code)
	})
}

func (s *Scheduler) Cancel(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.timers[code]; ok {
		t.Stop()
	}
	delete(s.timers, code)
	delete(s.at, code)
}
