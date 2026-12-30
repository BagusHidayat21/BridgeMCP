package oauthserver

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
)

func (s *Server) revokeFamilyLocked(familyID string) int {
	if familyID == "" {
		return 0
	}
	count := 0
	for hash, sess := range s.sessions {
		if sess.FamilyID == familyID {
			if sess.ActiveAccessJTI != "" {
				s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
			}
			delete(s.sessions, hash)
			count++
		}
	}
	return count
}

func (s *Server) issueTokensLocked(client *Client, familyID, issuer, resource, scope, subject string, snap config.Snapshot) (TokenResponse, error) {
	now := time.Now()
	nowSec := now.Unix()
	accessTTL := snap.OAuth.AccessTokenTTLSec
	if accessTTL < 300 {
		accessTTL = 3600
	}
	refreshTTL := snap.OAuth.RefreshTokenTTLSec
	if refreshTTL < 3600 {
		refreshTTL = 2592000
	}

	jti := "jti_" + randomHex(16)
	accessExp := nowSec + accessTTL
	claims := map[string]any{
		"iss":       issuer,
		"sub":       subject,
		"aud":       resource,
		"exp":       accessExp,
		"iat":       nowSec,
		"nbf":       nowSec,
		"jti":       jti,
		"client_id": client.ClientID,
		"scope":     scope,
	}
	accessJWT, err := s.keys.SignJWT(claims)
	if err != nil {
		return TokenResponse{}, err
	}

	refreshToken := "bmcp_rt_" + randomHex(32)
	refreshHash := sha256Hex(refreshToken)
	if familyID == "" {
		familyID = "fam_" + randomHex(12)
	}
	prevLastUsed := client.LastUsedAt
	s.sessions[refreshHash] = &RefreshSession{
		TokenHash:       refreshHash,
		FamilyID:        familyID,
		ClientID:        client.ClientID,
		ClientName:      client.ClientName,
		Issuer:          issuer,
		Resource:        resource,
		Scope:           scope,
		Subject:         subject,
		ActiveAccessJTI: jti,
		AccessExpiresAt: accessExp,
		CreatedAt:       now.UTC().Format(time.RFC3339),
		ExpiresAt:       nowSec + refreshTTL,
	}
	client.LastUsedAt = now.UTC().Format(time.RFC3339)

	if err := s.persistLocked(); err != nil {
		delete(s.sessions, refreshHash)
		client.LastUsedAt = prevLastUsed
		return TokenResponse{}, err
	}
	return TokenResponse{
		AccessToken:  accessJWT,
		TokenType:    "Bearer",
		ExpiresIn:    accessTTL,
		RefreshToken: refreshToken,
		Scope:        scope,
	}, nil
}

// ExchangeAuthCode validates an authorization code + PKCE S256 verifier and mints tokens.
func (s *Server) ExchangeAuthCode(clientID, clientSecret, rawCode, redirectURI, codeVerifier, resource string, snap config.Snapshot) (TokenResponse, *OAuthError) {
	if rawCode == "" || codeVerifier == "" {
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_request", Description: "code and code_verifier are required"}
	}
	hash := sha256Hex(rawCode)

	s.mu.Lock()
	s.pruneLocked(time.Now())
	client, authErr := s.authenticateClientLocked(clientID, clientSecret)
	if authErr != nil {
		s.mu.Unlock()
		return TokenResponse{}, authErr
	}
	ac, ok := s.authCodes[hash]
	if !ok {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid or expired authorization code"}
	}
	if ac.Used {
		familyID := ac.IssuedFamilyID
		s.revokeFamilyLocked(familyID)
		_ = s.persistLocked()
		s.mu.Unlock()
		s.recordAudit("oauth_code_replay_detected", 400, client.ClientID)
		s.notify()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Authorization code has already been used"}
	}
	if ac.ClientID != client.ClientID {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Authorization code was issued to another client"}
	}
	if redirectURI != "" && redirectURI != ac.RedirectURI {
		delete(s.authCodes, hash)
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "redirect_uri mismatch"}
	}
	if resource != "" && trimSlash(resource) != trimSlash(ac.Resource) {
		delete(s.authCodes, hash)
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_target", Description: "resource mismatch"}
	}
	if !VerifyPKCES256(codeVerifier, ac.CodeChallenge) {
		delete(s.authCodes, hash)
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid PKCE code_verifier"}
	}

	ac.Used = true
	familyID := "fam_" + randomHex(12)
	ac.IssuedFamilyID = familyID
	resp, err := s.issueTokensLocked(client, familyID, ac.Issuer, ac.Resource, ac.Scope, ac.Subject, snap)
	if err != nil {
		ac.Used = false
		ac.IssuedFamilyID = ""
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 500, Code: "server_error", Description: "Failed to issue tokens"}
	}
	s.mu.Unlock()
	s.recordAudit("oauth_token_issued", 200, client.ClientName)
	s.notify()
	return resp, nil
}

// ExchangeRefreshToken performs single-use refresh token rotation with family reuse detection.
func (s *Server) ExchangeRefreshToken(clientID, clientSecret, rawRefresh, resource string, snap config.Snapshot) (TokenResponse, *OAuthError) {
	if rawRefresh == "" {
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_request", Description: "refresh_token is required"}
	}
	hash := sha256Hex(rawRefresh)

	s.mu.Lock()
	s.pruneLocked(time.Now())
	client, authErr := s.authenticateClientLocked(clientID, clientSecret)
	if authErr != nil {
		s.mu.Unlock()
		return TokenResponse{}, authErr
	}
	sess, ok := s.sessions[hash]
	if !ok {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid or expired refresh token"}
	}
	if sess.ClientID != client.ClientID {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Refresh token was issued to another client"}
	}
	if sess.Used {
		familyID := sess.FamilyID
		s.revokeFamilyLocked(familyID)
		_ = s.persistLocked()
		s.mu.Unlock()
		s.recordAudit("oauth_reuse_detected", 400, client.ClientName+" ("+familyID+")")
		s.notify()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Refresh token reuse detected; session revoked"}
	}
	if resource != "" && trimSlash(resource) != trimSlash(sess.Resource) {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_target", Description: "resource mismatch"}
	}

	prevUsedAt := sess.UsedAt
	sess.Used = true
	sess.UsedAt = time.Now().Unix()
	addedRevokedJTI := false
	if sess.ActiveAccessJTI != "" {
		if _, already := s.revokedJTIs[sess.ActiveAccessJTI]; !already {
			s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
			addedRevokedJTI = true
		}
	}
	resp, err := s.issueTokensLocked(client, sess.FamilyID, sess.Issuer, sess.Resource, sess.Scope, sess.Subject, snap)
	if err != nil {
		sess.Used = false
		sess.UsedAt = prevUsedAt
		if addedRevokedJTI {
			delete(s.revokedJTIs, sess.ActiveAccessJTI)
		}
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 500, Code: "server_error", Description: "Failed to rotate tokens"}
	}
	s.mu.Unlock()
	s.recordAudit("oauth_token_refreshed", 200, client.ClientName)
	s.notify()
	return resp, nil
}

// RevokeToken revokes a refresh token family or an ES256 access token JTI (RFC 7009).
func (s *Server) RevokeToken(rawToken string) {
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return
	}
	changed := false
	detail := ""

	if security.LooksLikeJWT(trimmed) {
		if claims, err := s.keys.VerifyJWT(trimmed); err == nil {
			jti, _ := claims["jti"].(string)
			if jti != "" {
				exp := numericClaimInt64(claims, "exp")
				if exp == 0 {
					exp = time.Now().Add(24 * time.Hour).Unix()
				}
				s.mu.Lock()
				s.revokedJTIs[jti] = exp
				_ = s.persistLocked()
				s.mu.Unlock()
				changed = true
				detail = "access_token"
			}
		}
	} else {
		hash := sha256Hex(trimmed)
		s.mu.Lock()
		if sess, ok := s.sessions[hash]; ok {
			s.revokeFamilyLocked(sess.FamilyID)
			_ = s.persistLocked()
			changed = true
			detail = sess.ClientName
		}
		s.mu.Unlock()
	}

	if changed {
		s.recordAudit("oauth_token_revoked", 200, detail)
		s.notify()
	}
}

// RevokeSession revokes a single token family from the Local Console.
func (s *Server) RevokeSession(familyID string) bool {
	s.mu.Lock()
	removed := s.revokeFamilyLocked(familyID)
	if removed > 0 {
		_ = s.persistLocked()
	}
	s.mu.Unlock()
	if removed > 0 {
		s.recordAudit("oauth_token_revoked", 200, familyID)
		s.notify()
		return true
	}
	return false
}

// RevokeAllSessions revokes all active sessions and their active access token JTIs.
func (s *Server) RevokeAllSessions() int {
	s.mu.Lock()
	families := make(map[string]bool)
	for _, sess := range s.sessions {
		families[sess.FamilyID] = true
		if sess.ActiveAccessJTI != "" {
			s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
		}
	}
	s.sessions = make(map[string]*RefreshSession)
	_ = s.persistLocked()
	s.mu.Unlock()

	if len(families) > 0 {
		s.recordAudit("oauth_all_sessions_revoked", 200, fmt.Sprintf("%d session(s)", len(families)))
		s.notify()
	}
	return len(families)
}

// RotateSigningKey generates a fresh ES256 keypair, immediately invalidating old JWTs.
func (s *Server) RotateSigningKey() (string, error) {
	kid, err := s.keys.Rotate()
	if err != nil {
		return "", err
	}
	s.recordAudit("oauth_key_rotated", 200, kid)
	s.notify()
	return kid, nil
}

// KeyID returns the active ES256 key identifier.
func (s *Server) KeyID() string {
	return s.keys.KeyID()
}

// JWKS returns the public JWKS document for the built-in server.
func (s *Server) JWKS() map[string]any {
	return s.keys.JWKS()
}

// VerifyAccessToken validates an ES256 JWT issued by this built-in OAuth 2.1 server.
func (s *Server) VerifyAccessToken(token string, oauth config.OAuthConfig, expectedIssuer, expectedResourceURL string) security.OAuthVerifyResult {
	if !security.LooksLikeJWT(token) {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "Token is not a valid JWT"}
	}
	claims, err := s.keys.VerifyJWT(token)
	if err != nil {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: err.Error()}
	}

	nowSec := time.Now().Unix()
	skew := oauth.ClockSkewSec
	exp := numericClaimInt64(claims, "exp")
	if exp == 0 {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT missing required exp claim"}
	}
	if exp+skew < nowSec {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT has expired"}
	}
	if nbf := numericClaimInt64(claims, "nbf"); nbf > 0 && nbf-skew > nowSec {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT is not yet valid"}
	}

	if expectedIssuer != "" {
		tokenIss, _ := claims["iss"].(string)
		if trimSlash(tokenIss) != trimSlash(expectedIssuer) {
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT issuer mismatch"}
		}
	}

	expectedAud := oauth.Audience
	if expectedAud == "" {
		expectedAud = expectedResourceURL
	}
	if expectedAud != "" {
		normExpected := trimSlash(expectedAud)
		var audList []string
		switch a := claims["aud"].(type) {
		case string:
			audList = []string{trimSlash(a)}
		case []any:
			for _, item := range a {
				if str, ok := item.(string); ok {
					audList = append(audList, trimSlash(str))
				}
			}
		}
		if !slices.Contains(audList, normExpected) {
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT audience mismatch"}
		}
	}

	jti, _ := claims["jti"].(string)
	clientID, _ := claims["client_id"].(string)
	s.mu.Lock()
	if jti != "" {
		if _, revoked := s.revokedJTIs[jti]; revoked {
			s.mu.Unlock()
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "Token has been revoked"}
		}
	}
	if clientID != "" {
		if _, exists := s.clients[clientID]; !exists {
			s.mu.Unlock()
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "OAuth client no longer exists"}
		}
	}
	s.mu.Unlock()

	if len(oauth.RequiredScopes) > 0 {
		tokenScopes := make(map[string]bool)
		if sc, ok := claims["scope"].(string); ok {
			for _, tok := range strings.Fields(sc) {
				tokenScopes[tok] = true
			}
		}
		var missing []string
		for _, req := range oauth.RequiredScopes {
			if !tokenScopes[req] {
				missing = append(missing, req)
			}
		}
		if len(missing) > 0 {
			return security.OAuthVerifyResult{
				Status:      403,
				ErrCode:     "insufficient_scope",
				Description: "Missing required scope(s): " + strings.Join(missing, " "),
			}
		}
	}

	return security.OAuthVerifyResult{OK: true, Claims: claims}
}
