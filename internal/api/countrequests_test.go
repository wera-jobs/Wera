package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A 500 is a server error, unless the client had already gone (a closed
// tab, an aborted preview): then nobody saw it and it counts as 499.
func TestCountRequestsLeavesOutClientsThatLeft(t *testing.T) {
	s := &Server{}
	h := s.countRequests(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/x", nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/x", nil).WithContext(ctx))

	var requests, e4, e5 int64
	for _, rc := range s.requests.counts {
		requests += rc.Requests
		e4 += rc.Errors4xx
		e5 += rc.Errors5xx
	}
	if requests != 2 || e5 != 1 || e4 != 1 {
		t.Errorf("requests %d, 5xx %d, 4xx %d; want 2, 1 (the failure someone saw), 1 (the client that left)", requests, e5, e4)
	}
}
