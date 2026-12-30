package oauthserver

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const maxRateLimiterKeys = 1024

// RateLimiter is a bounded per-key sliding-window rate limiter.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string][]time.Time),
	}
}

// Allow returns true if key has performed fewer than limit actions within window.
func (rl *RateLimiter) Allow(key string, limit int, window time.Duration) bool {
	if limit <= 0 || window <= 0 {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if len(rl.buckets) >= maxRateLimiterKeys {
		for k, times := range rl.buckets {
			kept := pruneTimes(times, cutoff)
			if len(kept) == 0 {
				delete(rl.buckets, k)
			} else {
				rl.buckets[k] = kept
			}
		}
		// If still full after pruning expired entries, drop an arbitrary key.
		if len(rl.buckets) >= maxRateLimiterKeys {
			for k := range rl.buckets {
				delete(rl.buckets, k)
				break
			}
		}
	}

	kept := pruneTimes(rl.buckets[key], cutoff)
	if len(kept) >= limit {
		rl.buckets[key] = kept
		return false
	}
	rl.buckets[key] = append(kept, now)
	return true
}

func pruneTimes(times []time.Time, cutoff time.Time) []time.Time {
	if len(times) == 0 {
		return nil
	}
	idx := 0
	for idx < len(times) && times[idx].Before(cutoff) {
		idx++
	}
	if idx == len(times) {
		return nil
	}
	out := make([]time.Time, len(times)-idx)
	copy(out, times[idx:])
	return out
}

func isTrustedProxyHost(host string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	return addr.IsLoopback() || addr.IsPrivate()
}

// ClientIP extracts the caller IP, trusting CF-Connecting-IP only when the direct
// peer is a local loopback or private-network proxy (e.g. cloudflared).
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if isTrustedProxyHost(host) {
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
			first, _, _ := strings.Cut(cf, ",")
			first = strings.TrimSpace(first)
			if _, parseErr := netip.ParseAddr(first); parseErr == nil {
				return first
			}
		}
	}
	if host != "" {
		return host
	}
	return "unknown"
}
