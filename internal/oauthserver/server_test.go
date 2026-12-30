package oauthserver

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/mcp"
	"bridgemcp/internal/security"
)

func setupOAuthTestEnv(t *testing.T) (*httptest.Server, *config.Store, *Server, string) {
	t.Helper()
	dir := t.TempDir()
	cfg, _, err := config.LoadOrBootstrap(dir, "", config.Options{Port: 3847})
	if err != nil {
		t.Fatal(err)
	}
	mode := "oauth"
	provider := "builtin"
	if _, err := cfg.UpdateOAuth(config.OAuthPatch{Mode: &mode, Provider: &provider}); err != nil {
		t.Fatal(err)
	}

	auditStore := audit.NewStore(100)
	oauthSrv, err := NewServer(cfg, auditStore, func() int { return 3847 })
	if err != nil {
		t.Fatal(err)
	}
	verifier := security.NewOAuthVerifier()
	verifier.SetLocalVerifier(oauthSrv.VerifyAccessToken)
	approvals := approval.NewManager()
	mcpHandler := mcp.NewHandler(cfg, auditStore, verifier, mcp.NewRegistry(approvals), func() int { return 3847 })

	mux := http.NewServeMux()
	oauthSrv.Register(mux)
	mcpHandler.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, cfg, oauthSrv, dir
}

func pkcePair(verifier string) (string, string) {
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func doFormPost(t *testing.T, target string, vals url.Values, cookies []*http.Cookie) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, target, strings.NewReader(vals.Encode()))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestFullOAuth21FlowSecurityAndMCP(t *testing.T) {
	srv, cfg, oauthSrv, _ := setupOAuthTestEnv(t)
	ownerToken := cfg.Snapshot().AuthToken

	// 1. Discovery endpoints
	for _, ep := range []string{
		"/.well-known/oauth-protected-resource",
		"/.well-known/oauth-authorization-server",
		"/.well-known/jwks.json",
	} {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+ep, nil)
		req.Host = "127.0.0.1:3847"
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("%s failed: resp=%v err=%v", ep, resp, err)
		}
		_ = resp.Body.Close()
	}

	// 2. Dynamic Client Registration (bad redirect rejected, valid public client succeeds)
	badReg, _ := json.Marshal(map[string]any{
		"client_name":   "Evil",
		"redirect_uris": []string{"http://evil.example.com/cb"},
	})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/oauth/register", bytes.NewReader(badReg))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-loopback http redirect_uri, got %v %v", resp, err)
	}
	_ = resp.Body.Close()

	regBody, _ := json.Marshal(map[string]any{
		"client_name":                "Claude Desktop",
		"redirect_uris":              []string{"http://127.0.0.1/callback"},
		"token_endpoint_auth_method": "none",
	})
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/oauth/register", bytes.NewReader(regBody))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("DCR failed: %v %v", resp, err)
	}
	var regResp struct {
		ClientID string `json:"client_id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&regResp)
	_ = resp.Body.Close()
	if !strings.HasPrefix(regResp.ClientID, "bmcp_cli_") {
		t.Fatalf("unexpected client_id: %s", regResp.ClientID)
	}

	// 3. Open redirector prevention (unregistered redirect_uri returns 400 HTML, never 302)
	noRedir := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {regResp.ClientID},
		"redirect_uri":          {"https://attacker.example/steal"},
		"code_challenge":        {"abc"},
		"code_challenge_method": {"S256"},
	}
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/oauth/authorize?"+q.Encode(), nil)
	req.Host = "127.0.0.1:3847"
	resp, err = noRedir.Do(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid redirect_uri, got %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// 4. Reject PKCE plain
	q.Set("redirect_uri", "http://127.0.0.1:9999/callback")
	q.Set("code_challenge_method", "plain")
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/oauth/authorize?"+q.Encode(), nil)
	req.Host = "127.0.0.1:3847"
	resp, err = noRedir.Do(req)
	if err != nil || resp.StatusCode != http.StatusFound || !strings.Contains(resp.Header.Get("Location"), "error=invalid_request") {
		t.Fatalf("expected redirect error for plain PKCE, got %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// 5. Full Authorization Code + PKCE S256 via Consent Form POST (with CSRF cookie)
	verifier, challenge := pkcePair("abcdefghijklmnopqrstuvwxyz0123456789-._~ABCD")
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", "xyz123")
	q.Set("scope", "mcp:tools")
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/oauth/authorize?"+q.Encode(), nil)
	req.Host = "127.0.0.1:3847"
	resp, err = noRedir.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /oauth/authorize failed: %v %v", resp, err)
	}
	cookies := resp.Cookies()
	_ = resp.Body.Close()
	if len(cookies) == 0 {
		t.Fatalf("expected CSRF cookie")
	}
	pending := oauthSrv.Snapshot().PendingAuthorizations
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending auth, got %d", len(pending))
	}

	// Wrong CSRF cookie rejected
	csrfResp := doFormPost(t, srv.URL+"/oauth/authorize", url.Values{
		"request_id": {pending[0].ID},
		"csrf_token": {"wrong-csrf"},
		"action":     {"approve"},
		"secret":     {ownerToken},
	}, cookies)
	if csrfResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on CSRF mismatch, got %d", csrfResp.StatusCode)
	}
	_ = csrfResp.Body.Close()

	// Valid consent POST succeeds
	consentResp := doFormPost(t, srv.URL+"/oauth/authorize", url.Values{
		"request_id": {pending[0].ID},
		"csrf_token": {cookies[0].Value},
		"action":     {"approve"},
		"secret":     {ownerToken},
	}, cookies)
	if consentResp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 redirect after consent, got %d", consentResp.StatusCode)
	}
	loc, _ := url.Parse(consentResp.Header.Get("Location"))
	_ = consentResp.Body.Close()
	if loc.Query().Get("state") != "xyz123" || loc.Query().Get("code") == "" {
		t.Fatalf("unexpected callback URL: %s", loc.String())
	}
	code := loc.Query().Get("code")

	// 6. Bad PKCE verifier rejected and burns the authorization code immediately
	badTokResp := doFormPost(t, srv.URL+"/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {regResp.ClientID},
		"code":          {code},
		"redirect_uri":  {"http://127.0.0.1:9999/callback"},
		"code_verifier": {"WRONG_VERIFIER_012345678901234567890123456789"},
	}, nil)
	if badTokResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad PKCE verifier, got %d", badTokResp.StatusCode)
	}
	_ = badTokResp.Body.Close()

	burnedResp := doFormPost(t, srv.URL+"/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {regResp.ClientID},
		"code":          {code},
		"redirect_uri":  {"http://127.0.0.1:9999/callback"},
		"code_verifier": {verifier},
	}, nil)
	if burnedResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 because failed PKCE burns authorization code, got %d", burnedResp.StatusCode)
	}
	_ = burnedResp.Body.Close()

	// 7. Obtain a fresh authorization code and perform valid token exchange
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/oauth/authorize?"+q.Encode(), nil)
	req.Host = "127.0.0.1:3847"
	resp, err = noRedir.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("second GET /oauth/authorize failed: %v %v", resp, err)
	}
	cookies2 := resp.Cookies()
	_ = resp.Body.Close()
	if len(cookies2) == 0 {
		t.Fatalf("expected CSRF cookie on second authorize")
	}
	pending2 := oauthSrv.Snapshot().PendingAuthorizations
	if len(pending2) != 1 {
		t.Fatalf("expected 1 pending auth on second authorize, got %d", len(pending2))
	}
	consentResp2 := doFormPost(t, srv.URL+"/oauth/authorize", url.Values{
		"request_id": {pending2[0].ID},
		"csrf_token": {cookies2[0].Value},
		"action":     {"approve"},
		"secret":     {ownerToken},
	}, cookies2)
	if consentResp2.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 redirect after second consent, got %d", consentResp2.StatusCode)
	}
	loc2, _ := url.Parse(consentResp2.Header.Get("Location"))
	_ = consentResp2.Body.Close()
	code = loc2.Query().Get("code")
	if code == "" {
		t.Fatalf("expected fresh auth code in callback URL: %s", loc2.String())
	}

	tokResp := doFormPost(t, srv.URL+"/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {regResp.ClientID},
		"code":          {code},
		"redirect_uri":  {"http://127.0.0.1:9999/callback"},
		"code_verifier": {verifier},
	}, nil)
	if tokResp.StatusCode != http.StatusOK {
		t.Fatalf("token exchange failed: %d", tokResp.StatusCode)
	}
	var toks TokenResponse
	_ = json.NewDecoder(tokResp.Body).Decode(&toks)
	_ = tokResp.Body.Close()
	if toks.AccessToken == "" || toks.RefreshToken == "" {
		t.Fatalf("missing tokens: %+v", toks)
	}

	// 8. Access POST /mcp with issued ES256 JWT
	mcpPing := func(bearer string) int {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
		mreq, _ := http.NewRequest(http.MethodPost, srv.URL+"/mcp", bytes.NewReader(b))
		mreq.Host = "127.0.0.1:3847"
		mreq.Header.Set("Content-Type", "application/json")
		mreq.Header.Set("Accept", "application/json, text/event-stream")
		mreq.Header.Set("Authorization", "Bearer "+bearer)
		mresp, err := http.DefaultClient.Do(mreq)
		if err != nil {
			t.Fatal(err)
		}
		_ = mresp.Body.Close()
		return mresp.StatusCode
	}
	if st := mcpPing(toks.AccessToken); st != http.StatusOK {
		t.Fatalf("expected 200 on /mcp with ES256 JWT, got %d", st)
	}

	// 9. Authorization code replay revokes the issued session!
	replayResp := doFormPost(t, srv.URL+"/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {regResp.ClientID},
		"code":          {code},
		"redirect_uri":  {"http://127.0.0.1:9999/callback"},
		"code_verifier": {verifier},
	}, nil)
	if replayResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on code replay, got %d", replayResp.StatusCode)
	}
	_ = replayResp.Body.Close()
	if st := mcpPing(toks.AccessToken); st != http.StatusUnauthorized {
		t.Fatalf("expected 401 after code replay revocation, got %d", st)
	}
}

func TestRefreshRotationReuseAndKeyRotation(t *testing.T) {
	srv, cfg, oauthSrv, _ := setupOAuthTestEnv(t)

	// Manual client creation + confidential secret check
	client, secret, err := oauthSrv.RegisterClient(RegisterClientRequest{
		ClientName:              "Confidential App",
		RedirectURIs:            []string{"https://app.example.com/cb"},
		TokenEndpointAuthMethod: "client_secret_basic",
	}, false)
	if err != nil || secret == "" {
		t.Fatalf("confidential register failed: %+v", err)
	}

	// Approve via Local Console flow
	verifier, challenge := pkcePair("1234567890abcdefghijklmnopqrstuvwxyz-._~12345")
	p, createErr := oauthSrv.CreatePendingAuth(client, "https://app.example.com/cb", "mcp:tools", "st1", challenge, "http://127.0.0.1:3847/mcp", "http://127.0.0.1:3847", "127.0.0.1")
	if createErr != nil {
		t.Fatal(createErr)
	}
	ok, _, decErr := oauthSrv.DecidePendingAuth(p.ID, true)
	if !ok || decErr != nil {
		t.Fatalf("DecidePendingAuth failed: ok=%v err=%v", ok, decErr)
	}
	decision, redirURL, pollOK := oauthSrv.PollPendingAuth(p.ID, p.CSRFToken)
	if !pollOK || decision != "approved" {
		t.Fatalf("PollPendingAuth failed: decision=%s ok=%v", decision, pollOK)
	}
	u, _ := url.Parse(redirURL)
	code := u.Query().Get("code")

	toks1, tokErr := oauthSrv.ExchangeAuthCode(client.ClientID, secret, code, "https://app.example.com/cb", verifier, "", cfg.Snapshot())
	if tokErr != nil {
		t.Fatalf("ExchangeAuthCode failed: %+v", tokErr)
	}

	// Rotate refresh token
	toks2, tokErr := oauthSrv.ExchangeRefreshToken(client.ClientID, secret, toks1.RefreshToken, "", cfg.Snapshot())
	if tokErr != nil || toks2.RefreshToken == toks1.RefreshToken {
		t.Fatalf("refresh rotation failed: %+v", tokErr)
	}

	// Reusing toks1.RefreshToken must fail and revoke toks2 as well
	if _, reuseErr := oauthSrv.ExchangeRefreshToken(client.ClientID, secret, toks1.RefreshToken, "", cfg.Snapshot()); reuseErr == nil {
		t.Fatalf("expected error on refresh token reuse")
	}
	if res := oauthSrv.VerifyAccessToken(toks2.AccessToken, cfg.Snapshot().OAuth, "http://127.0.0.1:3847", "http://127.0.0.1:3847/mcp"); res.OK {
		t.Fatalf("expected access token to be revoked after reuse detection")
	}

	// Persistence reload check
	reloaded, reloadErr := NewServer(cfg, audit.NewStore(10), func() int { return 3847 })
	if reloadErr != nil {
		t.Fatal(reloadErr)
	}
	if _, exists := reloaded.GetClient(client.ClientID); !exists {
		t.Fatalf("expected client persisted across reload")
	}

	// Key rotation invalidates previously signed JWTs immediately
	p2, _ := oauthSrv.CreatePendingAuth(client, "https://app.example.com/cb", "mcp:tools", "st2", challenge, "http://127.0.0.1:3847/mcp", "http://127.0.0.1:3847", "127.0.0.1")
	oauthSrv.DecidePendingAuth(p2.ID, true)
	_, redir2, _ := oauthSrv.PollPendingAuth(p2.ID, p2.CSRFToken)
	u2, _ := url.Parse(redir2)
	toks3, tokErr := oauthSrv.ExchangeAuthCode(client.ClientID, secret, u2.Query().Get("code"), "https://app.example.com/cb", verifier, "", cfg.Snapshot())
	if tokErr != nil {
		t.Fatalf("ExchangeAuthCode 3 failed: %+v", tokErr)
	}
	if _, err := oauthSrv.RotateSigningKey(); err != nil {
		t.Fatal(err)
	}
	if res := oauthSrv.VerifyAccessToken(toks3.AccessToken, cfg.Snapshot().OAuth, "http://127.0.0.1:3847", "http://127.0.0.1:3847/mcp"); res.OK {
		t.Fatalf("expected old JWT rejected after signing key rotation")
	}

	// Revoke endpoint succeeds quietly (RFC 7009)
	revResp := doFormPost(t, srv.URL+"/oauth/revoke", url.Values{"token": {toks3.RefreshToken}}, nil)
	if revResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on revoke, got %d", revResp.StatusCode)
	}
	_ = revResp.Body.Close()
}
