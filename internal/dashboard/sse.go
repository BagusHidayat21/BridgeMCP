package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Broker fans out Server-Sent Events to connected loopback dashboard tabs.
type Broker struct {
	mu      sync.Mutex
	closed  bool
	clients map[chan []byte]struct{}
}

func NewBroker() *Broker {
	return &Broker{
		clients: make(map[chan []byte]struct{}),
	}
}

func (b *Broker) ClientCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.clients)
}

func encodeSSEFrame(event string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)), nil
}

// Broadcast pushes an SSE event to all active clients (drops slow clients instead of blocking).
func (b *Broker) Broadcast(event string, payload any) {
	frame, err := encodeSSEFrame(event, payload)
	if err != nil {
		return
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	for ch := range b.clients {
		select {
		case ch <- frame:
		default:
			// Slow client; drop frame rather than stalling server.
		}
	}
	b.mu.Unlock()
}

// ServeHTTP streams initialState immediately and then forwards broadcasts until disconnect.
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request, initialState func() any) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ch := make(chan []byte, 16)
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.clients, ch)
		b.mu.Unlock()
	}()

	if initialState != nil {
		if frame, err := encodeSSEFrame("state", initialState()); err == nil {
			_, _ = w.Write(frame)
			flusher.Flush()
		}
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case frame, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(frame); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// StartHeartbeat emits a lightweight uptime tick every second while clients are connected.
func (b *Broker) StartHeartbeat(ctx context.Context, uptimeFn func() int64) {
	ticker := time.NewTicker(1 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if b.ClientCount() > 0 && uptimeFn != nil {
					b.Broadcast("tick", map[string]int64{"uptimeSec": uptimeFn()})
				}
			}
		}
	}()
}

// CloseAll disconnects all active SSE client channels.
func (b *Broker) CloseAll() {
	b.mu.Lock()
	b.closed = true
	for ch := range b.clients {
		close(ch)
		delete(b.clients, ch)
	}
	b.mu.Unlock()
}
