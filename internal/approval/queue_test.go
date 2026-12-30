package approval

import (
	"context"
	"testing"
	"time"
)

func TestApprovalLifecycle(t *testing.T) {
	mgr := NewManager()

	// Approve
	ch := make(chan Outcome, 1)
	go func() {
		ch <- mgr.Request(context.Background(), RequestInput{
			Tool:      "edit_file",
			Summary:   "Edit a.txt",
			TimeoutMs: 5000,
		})
	}()
	deadline := time.Now().Add(time.Second)
	for len(mgr.ListPending()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	pending := mgr.ListPending()
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending item, got %d", len(pending))
	}
	found, _, dec := mgr.Decide(pending[0].ID, true, "")
	if !found || dec != "approved" {
		t.Fatalf("Decide failed: found=%v dec=%s", found, dec)
	}
	if out := <-ch; out.Decision != "approved" {
		t.Fatalf("expected approved, got %+v", out)
	}

	// Timeout
	if out := mgr.Request(context.Background(), RequestInput{Tool: "write_file", Summary: "Slow", TimeoutMs: 500}); out.Decision != "timeout" {
		t.Fatalf("expected timeout, got %+v", out)
	}

	// Context cancel
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out := mgr.Request(ctx, RequestInput{Tool: "run_command", Summary: "Cancel", TimeoutMs: 5000}); out.Decision != "cancelled" {
		t.Fatalf("expected cancelled, got %+v", out)
	}
}
