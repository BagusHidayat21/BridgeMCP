package tunnel

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

var tryCfRE = regexp.MustCompile(`https://([a-z0-9-]+\.trycloudflare\.com)`)

// Status mirrors web/src/types.ts TunnelStatus.
type Status struct {
	Available bool    `json:"available"`
	Running   bool    `json:"running"`
	PublicURL *string `json:"publicUrl"`
	Hostname  *string `json:"hostname"`
	StartedAt *string `json:"startedAt"`
	LastError *string `json:"lastError"`
}

// Manager owns the cloudflared Quick Tunnel subprocess lifecycle.
type Manager struct {
	mu               sync.Mutex
	available        bool
	starting         bool
	cmd              *exec.Cmd
	publicURL        string
	hostname         string
	startedAt        string
	lastError        string
	onHostnameChange func(nextHost, prevHost string)
}

func NewManager(onHostnameChange func(nextHost, prevHost string)) *Manager {
	_, err := exec.LookPath("cloudflared")
	return &Manager{
		available:        err == nil,
		onHostnameChange: onHostnameChange,
	}
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{
		Available: m.available,
		Running:   m.cmd != nil,
		PublicURL: strPtrOrNil(m.publicURL),
		Hostname:  strPtrOrNil(m.hostname),
		StartedAt: strPtrOrNil(m.startedAt),
		LastError: strPtrOrNil(m.lastError),
	}
}

func (m *Manager) Start(ctx context.Context, localURL string, timeout time.Duration) (Status, error) {
	m.mu.Lock()
	avail := m.available
	alreadyReady := m.cmd != nil && m.publicURL != ""
	if !avail {
		m.mu.Unlock()
		return m.Status(), errors.New("cloudflared is not installed on this machine")
	}
	if alreadyReady {
		m.mu.Unlock()
		return m.Status(), nil
	}
	if m.starting {
		m.mu.Unlock()
		return m.Status(), errors.New("tunnel startup already in progress")
	}
	m.starting = true
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.starting = false
		m.mu.Unlock()
	}()

	if timeout <= 0 {
		timeout = 25 * time.Second
	}

	m.Stop()

	cmd := exec.Command(
		"cloudflared",
		"tunnel",
		"--no-autoupdate",
		"--edge-ip-version", "4",
		"--protocol", "http2",
		"--url", localURL,
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return m.Status(), err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return m.Status(), err
	}
	if err := cmd.Start(); err != nil {
		m.mu.Lock()
		m.lastError = err.Error()
		m.mu.Unlock()
		return m.Status(), err
	}

	m.mu.Lock()
	m.cmd = cmd
	m.lastError = ""
	m.publicURL = ""
	m.hostname = ""
	m.startedAt = time.Now().UTC().Format(time.RFC3339)
	m.mu.Unlock()

	foundCh := make(chan string, 1)
	regCh := make(chan struct{}, 1)
	exitCh := make(chan error, 1)

	scan := func(r io.Reader) {
		sc := bufio.NewScanner(r)
		for sc.Scan() {
			line := sc.Text()
			if match := tryCfRE.FindStringSubmatch(line); len(match) > 1 {
				select {
				case foundCh <- strings.ToLower(match[1]):
				default:
				}
			}
			if strings.Contains(line, "Registered tunnel connection") {
				select {
				case regCh <- struct{}{}:
				default:
				}
			}
		}
	}
	go scan(stdout)
	go scan(stderr)

	go func() {
		waitErr := cmd.Wait()
		select {
		case exitCh <- waitErr:
		default:
		}
		m.mu.Lock()
		if m.cmd == cmd {
			prev := m.hostname
			m.cmd = nil
			m.publicURL = ""
			m.hostname = ""
			m.startedAt = ""
			m.mu.Unlock()
			if prev != "" && m.onHostnameChange != nil {
				m.onHostnameChange("", prev)
			}
			return
		}
		m.mu.Unlock()
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	var discovered string
	registered := false

	for discovered == "" || !registered {
		select {
		case h := <-foundCh:
			discovered = h
		case <-regCh:
			registered = true
		case <-exitCh:
			m.mu.Lock()
			m.lastError = "cloudflared exited early before establishing tunnel"
			m.mu.Unlock()
			m.Stop()
			return m.Status(), errors.New("cloudflared exited early before establishing tunnel")
		case <-ctx.Done():
			m.Stop()
			return m.Status(), ctx.Err()
		case <-timer.C:
			msg := "timed out waiting for Cloudflare Quick Tunnel"
			if discovered != "" {
				msg = "tunnel URL created, but failed to register with Cloudflare edge"
			}
			m.mu.Lock()
			m.lastError = msg
			m.mu.Unlock()
			m.Stop()
			return m.Status(), errors.New(msg)
		}
	}

	m.mu.Lock()
	prev := m.hostname
	m.hostname = discovered
	m.publicURL = "https://" + discovered
	m.mu.Unlock()

	if m.onHostnameChange != nil {
		m.onHostnameChange(discovered, prev)
	}
	return m.Status(), nil
}

func (m *Manager) Stop() Status {
	m.mu.Lock()
	cmd := m.cmd
	prev := m.hostname
	m.cmd = nil
	m.publicURL = ""
	m.hostname = ""
	m.startedAt = ""
	m.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	if prev != "" && m.onHostnameChange != nil {
		m.onHostnameChange("", prev)
	}
	return m.Status()
}
