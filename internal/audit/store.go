package audit

import (
	"log/slog"
	"sync"
	"time"
)

// Entry mirrors web/src/types.ts AuditEntry.
type Entry struct {
	ID         int64  `json:"id"`
	TS         string `json:"ts"`
	Event      string `json:"event"`
	Method     string `json:"method,omitempty"`
	RPCMethod  string `json:"rpcMethod,omitempty"`
	Status     int    `json:"status,omitempty"`
	DurationMs *int64 `json:"durationMs,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Stats mirrors web/src/types.ts AuditStats.
type Stats struct {
	StartedAt       string `json:"startedAt"`
	UptimeSec       int64  `json:"uptimeSec"`
	TotalRequests   int64  `json:"totalRequests"`
	BlockedRequests int64  `json:"blockedRequests"`
	ErrorRequests   int64  `json:"errorRequests"`
}

// Option sets optional fields on an audit Entry.
type Option func(*Entry)

func WithMethod(m string) Option    { return func(e *Entry) { e.Method = m } }
func WithRPCMethod(m string) Option { return func(e *Entry) { e.RPCMethod = m } }
func WithStatus(s int) Option       { return func(e *Entry) { e.Status = s } }
func WithDetail(d string) Option    { return func(e *Entry) { e.Detail = d } }
func WithDurationMs(d int64) Option { return func(e *Entry) { v := d; e.DurationMs = &v } }

// Store keeps a bounded in-memory history of recent audit events.
type Store struct {
	mu              sync.RWMutex
	maxEntries      int
	entries         []Entry
	startedAt       time.Time
	seq             int64
	totalRequests   int64
	blockedRequests int64
	errorRequests   int64
	nextListenerID  int
	listeners       map[int]func(Entry)
}

func NewStore(maxEntries int) *Store {
	if maxEntries <= 0 {
		maxEntries = 100
	}
	return &Store{
		maxEntries: maxEntries,
		entries:    make([]Entry, 0, maxEntries),
		startedAt:  time.Now().UTC(),
		listeners:  make(map[int]func(Entry)),
	}
}

func (s *Store) Subscribe(fn func(Entry)) func() {
	s.mu.Lock()
	id := s.nextListenerID
	s.nextListenerID++
	s.listeners[id] = fn
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.listeners, id)
		s.mu.Unlock()
	}
}

func (s *Store) Record(event string, opts ...Option) Entry {
	s.mu.Lock()
	s.seq++
	entry := Entry{
		ID:    s.seq,
		TS:    time.Now().UTC().Format(time.RFC3339Nano),
		Event: event,
	}
	for _, opt := range opts {
		opt(&entry)
	}

	switch event {
	case "mcp_request":
		s.totalRequests++
	case "http_guard_handled":
		if entry.Status == 401 || entry.Status == 403 {
			s.blockedRequests++
		}
	case "mcp_error":
		s.errorRequests++
	}

	if len(s.entries) < s.maxEntries {
		s.entries = append(s.entries, Entry{})
	}
	copy(s.entries[1:], s.entries[:len(s.entries)-1])
	s.entries[0] = entry

	cbs := make([]func(Entry), 0, len(s.listeners))
	for _, fn := range s.listeners {
		cbs = append(cbs, fn)
	}
	s.mu.Unlock()

	attrs := []any{"id", entry.ID, "event", entry.Event}
	if entry.Method != "" {
		attrs = append(attrs, "method", entry.Method)
	}
	if entry.RPCMethod != "" {
		attrs = append(attrs, "rpcMethod", entry.RPCMethod)
	}
	if entry.Status != 0 {
		attrs = append(attrs, "status", entry.Status)
	}
	if entry.DurationMs != nil {
		attrs = append(attrs, "durationMs", *entry.DurationMs)
	}
	if entry.Detail != "" {
		attrs = append(attrs, "detail", entry.Detail)
	}
	slog.Info("audit", attrs...)

	for _, fn := range cbs {
		fn(entry)
	}
	return entry
}

func (s *Store) Recent(limit int) []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.entries) {
		limit = len(s.entries)
	}
	out := make([]Entry, limit)
	copy(out, s.entries[:limit])
	return out
}

func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Stats{
		StartedAt:       s.startedAt.Format(time.RFC3339),
		UptimeSec:       int64(time.Since(s.startedAt).Seconds()),
		TotalRequests:   s.totalRequests,
		BlockedRequests: s.blockedRequests,
		ErrorRequests:   s.errorRequests,
	}
}
