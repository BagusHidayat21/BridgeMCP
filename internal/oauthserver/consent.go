package oauthserver

import (
	"fmt"
	"strings"
	"time"

	"bridgemcp/internal/config"
)

func toPendingSummary(p *PendingAuth) PendingAuthSummary {
	scopes := strings.Fields(p.Scope)
	if scopes == nil {
		scopes = make([]string, 0)
	}
	return PendingAuthSummary{
		ID:          p.ID,
		ClientID:    p.ClientID,
		ClientName:  p.ClientName,
		RedirectURI: p.RedirectURI,
		Scopes:      scopes,
		Resource:    p.Resource,
		RemoteIP:    p.RemoteIP,
		CreatedAt:   p.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:   p.ExpiresAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) CreatePendingAuth(client *Client, redirectURI, scope, state, codeChallenge, resource, issuer, remoteIP string) (*PendingAuth, error) {
	now := time.Now()
	p := &PendingAuth{
		ID:                  "auth_" + randomHex(16),
		CSRFToken:           randomHex(24),
		ClientID:            client.ClientID,
		ClientName:          client.ClientName,
		RedirectURI:         redirectURI,
		Scope:               scope,
		State:               state,
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: "S256",
		Resource:            resource,
		Issuer:              issuer,
		RemoteIP:            remoteIP,
		CreatedAt:           now,
		ExpiresAt:           now.Add(pendingAuthTTL),
	}

	s.mu.Lock()
	s.pruneLocked(now)
	if len(s.pendingAuths) >= maxPendingAuths {
		var oldestID string
		var oldestTime time.Time
		for id, cur := range s.pendingAuths {
			if oldestID == "" || cur.CreatedAt.Before(oldestTime) {
				oldestID = id
				oldestTime = cur.CreatedAt
			}
		}
		if oldestID != "" {
			delete(s.pendingAuths, oldestID)
		}
	}
	s.pendingAuths[p.ID] = p
	summary := toPendingSummary(p)
	s.mu.Unlock()

	s.notify()
	s.notifyPending(summary)
	return p, nil
}

func (s *Server) GetPendingAuth(id string) (*PendingAuth, bool) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok {
		s.mu.Unlock()
		return nil, false
	}
	cp := *p
	s.mu.Unlock()
	return &cp, true
}

func (s *Server) mintAuthCodeLocked(p *PendingAuth) string {
	now := time.Now()
	s.pruneLocked(now)
	if len(s.authCodes) >= maxAuthCodes {
		for h := range s.authCodes {
			delete(s.authCodes, h)
			break
		}
	}
	code := "bmcp_code_" + randomHex(24)
	hash := sha256Hex(code)
	s.authCodes[hash] = &AuthCode{
		Hash:          hash,
		ClientID:      p.ClientID,
		RedirectURI:   p.RedirectURI,
		Scope:         p.Scope,
		CodeChallenge: p.CodeChallenge,
		Resource:      p.Resource,
		Issuer:        p.Issuer,
		Subject:       "owner",
		ExpiresAt:     now.Add(authCodeTTL),
	}
	return code
}

// DecidePendingAuth approves or denies an in-flight OAuth request from the Local Console.
func (s *Server) DecidePendingAuth(id string, approve bool) (bool, PendingAuthSummary, error) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok || p.Decision != "" {
		s.mu.Unlock()
		return false, PendingAuthSummary{}, nil
	}
	summary := toPendingSummary(p)
	if approve {
		code := s.mintAuthCodeLocked(p)
		p.Decision = "approved"
		p.IssuedCode = code
		p.RedirectResult = appendQueryParams(p.RedirectURI, map[string]string{
			"code":  code,
			"state": p.State,
		})
	} else {
		p.Decision = "denied"
		p.RedirectResult = appendQueryParams(p.RedirectURI, map[string]string{
			"error":             "access_denied",
			"error_description": "Authorization denied by owner",
			"state":             p.State,
		})
	}
	s.mu.Unlock()

	if approve {
		s.recordAudit("oauth_auth_approved", 200, summary.ClientName+" (console)")
	} else {
		s.recordAudit("oauth_auth_denied", 200, summary.ClientName+" (console)")
	}
	s.notify()
	return true, summary, nil
}

// SubmitConsentForm handles POST /oauth/authorize consent submissions with CSRF + brute-force checks.
func (s *Server) SubmitConsentForm(id, csrfToken, action, secret string, snap config.Snapshot) (redirectURL string, errMsg string, status int) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok {
		s.mu.Unlock()
		return "", "Authorization request expired or not found.", 400
	}
	if !constantTimeEqualSHA256(csrfToken, p.CSRFToken) {
		s.mu.Unlock()
		return "", "Invalid CSRF token. Please reload the authorization page.", 403
	}
	if p.Decision != "" {
		res := p.RedirectResult
		delete(s.pendingAuths, id)
		s.mu.Unlock()
		s.notify()
		return res, "", 302
	}
	if action == "deny" {
		res := appendQueryParams(p.RedirectURI, map[string]string{
			"error":             "access_denied",
			"error_description": "Authorization denied by owner",
			"state":             p.State,
		})
		clientName := p.ClientName
		delete(s.pendingAuths, id)
		s.mu.Unlock()
		s.recordAudit("oauth_auth_denied", 200, clientName+" (consent page)")
		s.notify()
		return res, "", 302
	}
	if p.FailedAttempts >= maxSecretAttempts {
		s.mu.Unlock()
		return "", "Too many invalid attempts. Please restart authorization.", 429
	}
	if !VerifyOwnerSecret(secret, snap) {
		p.FailedAttempts++
		remaining := maxSecretAttempts - p.FailedAttempts
		clientName := p.ClientName
		s.mu.Unlock()
		s.recordAudit("oauth_auth_failed", 401, fmt.Sprintf("%s (bad secret, %d left)", clientName, remaining))
		if remaining <= 0 {
			return "", "Too many invalid attempts. Please restart authorization.", 429
		}
		return "", "Invalid BridgeMCP token or owner passphrase.", 401
	}

	code := s.mintAuthCodeLocked(p)
	res := appendQueryParams(p.RedirectURI, map[string]string{
		"code":  code,
		"state": p.State,
	})
	clientName := p.ClientName
	delete(s.pendingAuths, id)
	s.mu.Unlock()

	s.recordAudit("oauth_auth_approved", 200, clientName+" (consent page)")
	s.notify()
	return res, "", 302
}

// PollPendingAuth allows the consent page to auto-redirect once approved/denied in the Local Console.
func (s *Server) PollPendingAuth(id, csrfToken string) (decision string, redirectURL string, ok bool) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, exists := s.pendingAuths[id]
	if !exists {
		s.mu.Unlock()
		return "expired", "", false
	}
	if !constantTimeEqualSHA256(csrfToken, p.CSRFToken) {
		s.mu.Unlock()
		return "forbidden", "", false
	}
	if p.Decision == "" {
		s.mu.Unlock()
		return "pending", "", true
	}
	decision = p.Decision
	redirectURL = p.RedirectResult
	delete(s.pendingAuths, id)
	s.mu.Unlock()
	s.notify()
	return decision, redirectURL, true
}
