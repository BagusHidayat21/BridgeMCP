package audit

import "testing"

func TestStoreCapAndStats(t *testing.T) {
	s := NewStore(3)
	got := 0
	unsub := s.Subscribe(func(Entry) {
		_ = s.Recent(5)
		got++
	})
	defer unsub()

	s.Record("mcp_request", WithMethod("POST"), WithRPCMethod("tools/list"), WithStatus(200), WithDurationMs(4))
	s.Record("http_guard_handled", WithMethod("POST"), WithStatus(401))
	s.Record("mcp_error", WithStatus(500), WithDetail("boom"))
	s.Record("mcp_request", WithMethod("POST"), WithRPCMethod("ping"), WithStatus(200))

	if len(s.Recent(10)) != 3 {
		t.Fatalf("expected cap=3, got %d", len(s.Recent(10)))
	}
	st := s.Stats()
	if st.TotalRequests != 2 || st.BlockedRequests != 1 || st.ErrorRequests != 1 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	if got != 4 {
		t.Fatalf("expected 4 notifications, got %d", got)
	}
}
