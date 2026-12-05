package api

import (
	"context"
	"sync"
)

// userWork keeps a cancel for each background task started for a user
// (matching, scoring an added job), so deleting the account stops them
// instead of leaving them paying for AI calls about nobody (#362).
type userWork struct {
	mu   sync.Mutex
	next int
	m    map[int64]map[int]context.CancelFunc
}

// forUser returns a context for background work on the user's behalf,
// and a done func to call when the work ends.
func (s *Server) forUser(parent context.Context, userID int64) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	w := &s.work
	w.mu.Lock()
	if w.m == nil {
		w.m = map[int64]map[int]context.CancelFunc{}
	}
	if w.m[userID] == nil {
		w.m[userID] = map[int]context.CancelFunc{}
	}
	w.next++
	id := w.next
	w.m[userID][id] = cancel
	w.mu.Unlock()
	return ctx, func() {
		cancel()
		w.mu.Lock()
		delete(w.m[userID], id)
		if len(w.m[userID]) == 0 {
			delete(w.m, userID)
		}
		w.mu.Unlock()
	}
}

// stopUserWork cancels every background task running for the user.
func (s *Server) stopUserWork(userID int64) int {
	w := &s.work
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, cancel := range w.m[userID] {
		cancel()
		n++
	}
	delete(w.m, userID)
	return n
}

// matchInBackground runs MatchUser for the user after the request, as
// work that deleting the account stops.
func (s *Server) matchInBackground(userID int64) {
	s.background("match user", func() {
		ctx, done := s.forUser(context.Background(), userID)
		defer done()
		s.MatchUser(ctx, userID)
	})
}
