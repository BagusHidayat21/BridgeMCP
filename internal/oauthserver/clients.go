package oauthserver

import (
	"errors"
	"slices"
	"strings"
	"time"
)

const maxRedirectURIsPerClient = 10

func cloneClient(c *Client) *Client {
	if c == nil {
		return nil
	}
	cp := *c
	cp.RedirectURIs = slices.Clone(c.RedirectURIs)
	cp.GrantTypes = slices.Clone(c.GrantTypes)
	cp.ResponseTypes = slices.Clone(c.ResponseTypes)
	cp.Scopes = slices.Clone(c.Scopes)
	return &cp
}

func (s *Server) RegisterClient(req RegisterClientRequest, dynamic bool) (*Client, string, *OAuthError) {
	if len(req.RedirectURIs) == 0 {
		return nil, "", &OAuthError{Status: 400, Code: "invalid_redirect_uri", Description: "At least one redirect_uri is required"}
	}
	if len(req.RedirectURIs) > maxRedirectURIsPerClient {
		return nil, "", &OAuthError{Status: 400, Code: "invalid_redirect_uri", Description: "Too many redirect_uris (max 10)"}
	}
	cleanRedirects := make([]string, 0, len(req.RedirectURIs))
	for _, uri := range req.RedirectURIs {
		trimmed := strings.TrimSpace(uri)
		if err := ValidateRedirectURI(trimmed); err != nil {
			return nil, "", &OAuthError{Status: 400, Code: "invalid_redirect_uri", Description: err.Error()}
		}
		if !slices.Contains(cleanRedirects, trimmed) {
			cleanRedirects = append(cleanRedirects, trimmed)
		}
	}

	authMethod := strings.ToLower(strings.TrimSpace(req.TokenEndpointAuthMethod))
	if authMethod == "" {
		authMethod = "none"
	}
	switch authMethod {
	case "none", "client_secret_post", "client_secret_basic":
	default:
		return nil, "", &OAuthError{Status: 400, Code: "invalid_client_metadata", Description: "Unsupported token_endpoint_auth_method"}
	}

	grantTypes := make([]string, 0, len(req.GrantTypes))
	for _, gt := range req.GrantTypes {
		gt = strings.TrimSpace(gt)
		if gt == "authorization_code" || gt == "refresh_token" {
			if !slices.Contains(grantTypes, gt) {
				grantTypes = append(grantTypes, gt)
			}
		}
	}
	if len(grantTypes) == 0 {
		grantTypes = []string{"authorization_code", "refresh_token"}
	}

	respTypes := []string{"code"}
	if len(req.ResponseTypes) > 0 && !slices.Contains(req.ResponseTypes, "code") {
		return nil, "", &OAuthError{Status: 400, Code: "invalid_client_metadata", Description: "Only response_type=code is supported"}
	}

	clientName := strings.TrimSpace(req.ClientName)
	if clientName == "" {
		clientName = "MCP Client"
	}
	if runes := []rune(clientName); len(runes) > 80 {
		clientName = string(runes[:80])
	}

	snap := s.cfg.Snapshot()
	scopes := s.normalizeRequestedScopes(req.Scope, snap)
	clientID := "bmcp_cli_" + randomHex(16)
	rawSecret := ""
	secretHash := ""
	if authMethod == "client_secret_post" || authMethod == "client_secret_basic" {
		rawSecret = "bmcp_sec_" + randomHex(32)
		secretHash = sha256Hex(rawSecret)
	}

	client := &Client{
		ClientID:                clientID,
		ClientSecretHash:        secretHash,
		ClientName:              clientName,
		RedirectURIs:            cleanRedirects,
		GrantTypes:              grantTypes,
		ResponseTypes:           respTypes,
		TokenEndpointAuthMethod: authMethod,
		Scopes:                  scopes,
		Dynamic:                 dynamic,
		CreatedAt:               time.Now().UTC().Format(time.RFC3339),
	}

	s.mu.Lock()
	if dynamic {
		s.evictDynamicClientIfFullLocked()
	}
	s.clients[clientID] = client
	err := s.persistLocked()
	out := cloneClient(client)
	s.mu.Unlock()
	if err != nil {
		return nil, "", &OAuthError{Status: 500, Code: "server_error", Description: "Failed to persist client"}
	}
	s.recordAudit("oauth_client_registered", 201, out.ClientName+" ("+out.ClientID+")")
	s.notify()
	return out, rawSecret, nil
}

func (s *Server) evictDynamicClientIfFullLocked() {
	dynCount := 0
	for _, c := range s.clients {
		if c.Dynamic {
			dynCount++
		}
	}
	if dynCount < maxDynamicClients {
		return
	}
	activeClients := make(map[string]bool)
	nowSec := time.Now().Unix()
	for _, sess := range s.sessions {
		if !sess.Used && sess.ExpiresAt > nowSec {
			activeClients[sess.ClientID] = true
		}
	}
	var victim *Client
	for _, c := range s.clients {
		if !c.Dynamic || activeClients[c.ClientID] {
			continue
		}
		if victim == nil || c.CreatedAt < victim.CreatedAt {
			victim = c
		}
	}
	if victim == nil {
		for _, c := range s.clients {
			if !c.Dynamic {
				continue
			}
			if victim == nil || c.CreatedAt < victim.CreatedAt {
				victim = c
			}
		}
	}
	if victim != nil {
		delete(s.clients, victim.ClientID)
	}
}

func (s *Server) DeleteClient(clientID string) error {
	target := strings.TrimSpace(clientID)
	s.mu.Lock()
	if _, ok := s.clients[target]; !ok {
		s.mu.Unlock()
		return errors.New("client not found")
	}
	delete(s.clients, target)
	s.revokeByClientLocked(target)
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.recordAudit("oauth_client_deleted", 200, target)
	s.notify()
	return nil
}

func (s *Server) revokeByClientLocked(clientID string) {
	for hash, sess := range s.sessions {
		if sess.ClientID == clientID {
			if sess.ActiveAccessJTI != "" {
				s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
			}
			delete(s.sessions, hash)
		}
	}
	for hash, ac := range s.authCodes {
		if ac.ClientID == clientID {
			delete(s.authCodes, hash)
		}
	}
	for id, p := range s.pendingAuths {
		if p.ClientID == clientID {
			delete(s.pendingAuths, id)
		}
	}
}

func (s *Server) GetClient(clientID string) (*Client, bool) {
	s.mu.Lock()
	c, ok := s.clients[clientID]
	out := cloneClient(c)
	s.mu.Unlock()
	return out, ok
}

func (s *Server) authenticateClientLocked(clientID, clientSecret string) (*Client, *OAuthError) {
	c, ok := s.clients[clientID]
	if !ok {
		return nil, &OAuthError{Status: 401, Code: "invalid_client", Description: "Unknown client_id"}
	}
	if c.TokenEndpointAuthMethod == "none" {
		return c, nil
	}
	if clientSecret == "" || !constantTimeEqualSHA256(sha256Hex(clientSecret), c.ClientSecretHash) {
		return nil, &OAuthError{Status: 401, Code: "invalid_client", Description: "Invalid client credentials"}
	}
	return c, nil
}
