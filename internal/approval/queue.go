package approval

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"bridgemcp/internal/security"
)

const maxPreviewChars = 1200

// Preview mirrors web/src/types.ts ApprovalPreview.
type Preview struct {
	Path      string   `json:"path,omitempty"`
	OldText   string   `json:"oldText,omitempty"`
	NewText   string   `json:"newText,omitempty"`
	Existed   *bool    `json:"existed,omitempty"`
	EntryType string   `json:"entryType,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	Bin       string   `json:"bin,omitempty"`
	Args      []string `json:"args,omitempty"`
	Cwd       string   `json:"cwd,omitempty"`
	TimeoutMs int      `json:"timeoutMs,omitempty"`
}

// Pending mirrors web/src/types.ts PendingApproval.
type Pending struct {
	ID        string  `json:"id"`
	Tool      string  `json:"tool"`
	Summary   string  `json:"summary"`
	Preview   Preview `json:"preview"`
	CreatedAt string  `json:"createdAt"`
	ExpiresAt string  `json:"expiresAt"`
}

// Outcome represents the final resolution of an approval request.
type Outcome struct {
	Decision string // approved | denied | timeout | cancelled
	Reason   string
}

// RequestInput configures a HITL approval prompt.
type RequestInput struct {
	Tool      string
	Summary   string
	Preview   Preview
	TimeoutMs int
}

type pendingEntry struct {
	item   Pending
	ch     chan Outcome
	cancel context.CancelFunc
	once   sync.Once
}

func (e *pendingEntry) resolve(o Outcome) {
	e.once.Do(func() {
		e.ch <- o
		close(e.ch)
	})
}

func sanitizeText(s string) string {
	redacted := security.RedactSecrets(s)
	runes := []rune(redacted)
	if len(runes) <= maxPreviewChars {
		return redacted
	}
	return fmt.Sprintf("%s\n... (+%d chars truncated)", string(runes[:maxPreviewChars]), len(runes)-maxPreviewChars)
}

func sanitizePreview(p Preview) Preview {
	out := p
	if p.OldText != "" {
		out.OldText = sanitizeText(p.OldText)
	}
	if p.NewText != "" {
		out.NewText = sanitizeText(p.NewText)
	}
	if p.Reason != "" {
		out.Reason = sanitizeText(p.Reason)
	}
	if len(p.Args) > 0 {
		out.Args = make([]string, len(p.Args))
		for i, a := range p.Args {
			out.Args[i] = security.RedactSecrets(a)
		}
	}
	return out
}

func shortID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "apr_" + hex.EncodeToString(b)
}

// Manager coordinates in-memory Human-in-the-Loop approvals for mutating tools.
type Manager struct {
	mu             sync.RWMutex
	pending        map[string]*pendingEntry
	order          []string
	nextListenerID int
	listeners      map[int]func()
	onPending      func(ctx context.Context, item Pending)
}

func NewManager() *Manager {
	return &Manager{
		pending:   make(map[string]*pendingEntry),
		order:     make([]string, 0),
		listeners: make(map[int]func()),
	}
}

// SetOnPending attaches a hook (e.g., OS notification / native dialog fallback).
func (m *Manager) SetOnPending(fn func(ctx context.Context, item Pending)) {
	m.mu.Lock()
	m.onPending = fn
	m.mu.Unlock()
}

func (m *Manager) Subscribe(fn func()) func() {
	m.mu.Lock()
	id := m.nextListenerID
	m.nextListenerID++
	m.listeners[id] = fn
	m.mu.Unlock()
	return func() {
		m.mu.Lock()
		delete(m.listeners, id)
		m.mu.Unlock()
	}
}

func (m *Manager) notify() {
	m.mu.RLock()
	cbs := make([]func(), 0, len(m.listeners))
	for _, fn := range m.listeners {
		cbs = append(cbs, fn)
	}
	m.mu.RUnlock()
	for _, fn := range cbs {
		fn()
	}
}

// ListPending returns currently waiting approval items (never nil).
func (m *Manager) ListPending() []Pending {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Pending, 0, len(m.order))
	for _, id := range m.order {
		if entry, ok := m.pending[id]; ok {
			out = append(out, entry.item)
		}
	}
	return out
}

func (m *Manager) remove(id string) {
	m.mu.Lock()
	delete(m.pending, id)
	for i, existing := range m.order {
		if existing == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	m.mu.Unlock()
}

// Request enqueues an approval request and waits for decision, timeout, or ctx cancellation.
func (m *Manager) Request(ctx context.Context, input RequestInput) Outcome {
	if ctx.Err() != nil {
		return Outcome{Decision: "cancelled", Reason: "Client disconnected before approval"}
	}

	timeoutMs := input.TimeoutMs
	if timeoutMs < 500 {
		timeoutMs = 500
	}
	if timeoutMs > 300000 {
		timeoutMs = 300000
	}

	now := time.Now().UTC()
	summary := security.RedactSecrets(input.Summary)
	if runes := []rune(summary); len(runes) > 200 {
		summary = string(runes[:200])
	}

	item := Pending{
		ID:        shortID(),
		Tool:      input.Tool,
		Summary:   summary,
		Preview:   sanitizePreview(input.Preview),
		CreatedAt: now.Format(time.RFC3339Nano),
		ExpiresAt: now.Add(time.Duration(timeoutMs) * time.Millisecond).Format(time.RFC3339Nano),
	}

	waitCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	entry := &pendingEntry{
		item:   item,
		ch:     make(chan Outcome, 1),
		cancel: cancel,
	}

	m.mu.Lock()
	m.pending[item.ID] = entry
	m.order = append(m.order, item.ID)
	hook := m.onPending
	m.mu.Unlock()

	m.notify()
	if hook != nil {
		go hook(waitCtx, item)
	}

	var outcome Outcome
	select {
	case outcome = <-entry.ch:
	case <-waitCtx.Done():
		select {
		case outcome = <-entry.ch:
		default:
			if ctx.Err() != nil {
				outcome = Outcome{Decision: "cancelled", Reason: "Client disconnected while awaiting approval"}
			} else {
				outcome = Outcome{Decision: "timeout", Reason: fmt.Sprintf("No response within %ds", timeoutMs/1000)}
			}
			entry.resolve(outcome)
		}
	}

	cancel()
	m.remove(item.ID)
	m.notify()
	return outcome
}

// Decide resolves a pending approval item.
func (m *Manager) Decide(id string, approve bool, reason string) (bool, Pending, string) {
	m.mu.RLock()
	entry, ok := m.pending[id]
	m.mu.RUnlock()
	if !ok {
		return false, Pending{}, ""
	}
	decision := "denied"
	if approve {
		decision = "approved"
	}
	entry.resolve(Outcome{Decision: decision, Reason: strings.TrimSpace(reason)})
	return true, entry.item, decision
}

// DenyAll cancels all pending approval requests.
func (m *Manager) DenyAll(reason string) {
	m.mu.RLock()
	entries := make([]*pendingEntry, 0, len(m.pending))
	for _, entry := range m.pending {
		entries = append(entries, entry)
	}
	m.mu.RUnlock()
	for _, entry := range entries {
		entry.resolve(Outcome{Decision: "cancelled", Reason: reason})
	}
}
