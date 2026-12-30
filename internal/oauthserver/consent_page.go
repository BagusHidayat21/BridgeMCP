package oauthserver

import (
	"html/template"
	"net/http"
)

type consentPageData struct {
	Nonce       string
	RequestID   string
	CSRFToken   string
	ClientName  string
	ClientID    string
	RedirectURI string
	Scopes      []string
	Resource    string
	ErrorMsg    string
}

type errorPageData struct {
	Title   string
	Message string
}

var consentTemplate = template.Must(template.New("consent").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Authorize Access — BridgeMCP</title>
<style>
  :root {
    color-scheme: light dark;
    --bg: #f6f6f7;
    --card: #ffffff;
    --border: #e5e5e7;
    --text: #111113;
    --muted: #66666e;
    --accent: #ea580c;
    --accent-hover: #c2410c;
    --subtle: #f4f4f5;
    --danger-bg: #fef2f2;
    --danger-border: #fecaca;
    --danger-text: #b91c1c;
  }
  @media (prefers-color-scheme: dark) {
    :root {
      --bg: #0a0a0a;
      --card: #141414;
      --border: #262626;
      --text: #fafafa;
      --muted: #a1a1aa;
      --accent: #f97316;
      --accent-hover: #ea580c;
      --subtle: #1c1c1e;
      --danger-bg: rgba(127, 29, 29, 0.3);
      --danger-border: rgba(153, 27, 27, 0.7);
      --danger-text: #fca5a5;
    }
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: var(--bg);
    color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    line-height: 1.45;
  }
  .card {
    width: 100%;
    max-width: 440px;
    background: var(--card);
    border: 1px solid var(--border);
    border-radius: 18px;
    padding: 24px;
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.08);
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 16px;
  }
  .brand-title { font-size: 14px; font-weight: 600; }
  .brand-sub { font-size: 11px; color: var(--muted); }
  h1 { font-size: 19px; font-weight: 650; margin: 0 0 6px; letter-spacing: -0.015em; }
  .lead { font-size: 13px; color: var(--muted); margin: 0 0 18px; }
  .meta {
    background: var(--subtle);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 12px 14px;
    margin-bottom: 16px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    font-size: 12px;
  }
  .row { display: flex; justify-content: space-between; gap: 12px; align-items: baseline; }
  .k { color: var(--muted); flex-shrink: 0; }
  .v {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    word-break: break-all;
    text-align: right;
  }
  .scopes { display: flex; flex-wrap: wrap; gap: 6px; justify-content: flex-end; }
  .pill {
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--card);
    border: 1px solid var(--border);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11px;
  }
  .err {
    margin-bottom: 14px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--danger-bg);
    border: 1px solid var(--danger-border);
    color: var(--danger-text);
    font-size: 12px;
  }
  label { display: block; font-size: 12px; font-weight: 500; margin-bottom: 6px; }
  input[type=password] {
    width: 100%;
    height: 40px;
    padding: 0 12px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--subtle);
    color: var(--text);
    font-size: 13px;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    outline: none;
  }
  input[type=password]:focus { border-color: var(--accent); }
  .hint { font-size: 11px; color: var(--muted); margin: 8px 0 18px; }
  .actions { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
  button {
    height: 40px;
    border-radius: 10px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    border: 1px solid transparent;
  }
  .btn-primary { background: var(--accent); color: #ffffff; }
  .btn-primary:hover { background: var(--accent-hover); }
  .btn-secondary {
    background: var(--subtle);
    border-color: var(--border);
    color: var(--text);
  }
  .live {
    margin-top: 14px;
    font-size: 11px;
    color: var(--muted);
    text-align: center;
  }
</style>
</head>
<body>
  <main class="card">
    <div class="brand">
      <svg width="28" height="28" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
        <rect width="100" height="100" rx="22" fill="#ea580c"/>
        <rect x="22" y="45.5" width="56" height="9" rx="4.5" fill="#ffffff"/>
        <circle cx="22" cy="22" r="9.25" fill="#ffffff"/>
        <circle cx="50" cy="22" r="9.25" fill="#ffffff" fill-opacity="0.34"/>
        <circle cx="78" cy="22" r="9.25" fill="#ffffff"/>
        <circle cx="22" cy="50" r="9.25" fill="#ffffff"/>
        <circle cx="50" cy="50" r="9.25" fill="#ffffff"/>
        <circle cx="78" cy="50" r="9.25" fill="#ffffff"/>
        <circle cx="22" cy="78" r="9.25" fill="#ffffff"/>
        <circle cx="50" cy="78" r="9.25" fill="#ffffff" fill-opacity="0.34"/>
        <circle cx="78" cy="78" r="9.25" fill="#ffffff"/>
      </svg>
      <div>
        <div class="brand-title">BridgeMCP</div>
        <div class="brand-sub">Self-Hosted OAuth 2.1 Server</div>
      </div>
    </div>

    <h1>Authorize {{.ClientName}}</h1>
    <p class="lead">This application is requesting access to your local BridgeMCP tools.</p>

    <div class="meta">
      <div class="row"><span class="k">Client ID</span><span class="v">{{.ClientID}}</span></div>
      <div class="row"><span class="k">Redirect URI</span><span class="v">{{.RedirectURI}}</span></div>
      <div class="row"><span class="k">Resource</span><span class="v">{{.Resource}}</span></div>
      <div class="row">
        <span class="k">Scopes</span>
        <span class="scopes">{{range .Scopes}}<span class="pill">{{.}}</span>{{end}}</span>
      </div>
    </div>

    {{if .ErrorMsg}}<div class="err">{{.ErrorMsg}}</div>{{end}}

    <form method="POST" action="/oauth/authorize" autocomplete="off">
      <input type="hidden" name="request_id" value="{{.RequestID}}">
      <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
      <label for="secret">BridgeMCP Token / Owner Passphrase</label>
      <input id="secret" name="secret" type="password" placeholder="Enter secret or approve in local console" autocomplete="current-password">
      <p class="hint">You can enter your secret above, or approve directly from the BridgeMCP Local Console popup.</p>
      <div class="actions">
        <button class="btn-secondary" type="submit" name="action" value="deny">Deny</button>
        <button class="btn-primary" type="submit" name="action" value="approve">Authorize</button>
      </div>
    </form>

    <div class="live">Waiting for approval (auto-redirects if decided in Local Console)...</div>
  </main>

  <script nonce="{{.Nonce}}">
    (function() {
      var reqId = {{.RequestID}};
      var timer = setInterval(function() {
        fetch('/oauth/authorize/status?request_id=' + encodeURIComponent(reqId), {
          credentials: 'same-origin',
          cache: 'no-store'
        }).then(function(r) {
          if (!r.ok) { clearInterval(timer); return null; }
          return r.json();
        }).then(function(d) {
          if (!d) return;
          if ((d.status === 'approved' || d.status === 'denied') && d.redirectUrl) {
            clearInterval(timer);
            window.location.replace(d.redirectUrl);
          } else if (d.status === 'expired') {
            clearInterval(timer);
          }
        }).catch(function() {});
      }, 1200);
    })();
  </script>
</body>
</html>`))

var errorTemplate = template.Must(template.New("error").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>{{.Title}} — BridgeMCP</title>
<style>
  :root { color-scheme: light dark; }
  body {
    margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center;
    padding: 20px; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    background: #0a0a0a; color: #fafafa;
  }
  .card {
    max-width: 420px; width: 100%; padding: 24px; border-radius: 16px;
    background: #141414; border: 1px solid #262626;
  }
  h1 { font-size: 18px; margin: 0 0 8px; }
  p { font-size: 13px; color: #a1a1aa; margin: 0; line-height: 1.5; }
</style>
</head>
<body>
  <main class="card">
    <h1>{{.Title}}</h1>
    <p>{{.Message}}</p>
  </main>
</body>
</html>`))

func applyConsentHeaders(w http.ResponseWriter, scriptNonce string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	csp := "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'"
	if scriptNonce != "" {
		csp += "; script-src 'nonce-" + scriptNonce + "'"
	}
	w.Header().Set("Content-Security-Policy", csp)
}

func renderConsentPage(w http.ResponseWriter, status int, data consentPageData) {
	if data.Nonce == "" {
		data.Nonce = randomHex(16)
	}
	applyConsentHeaders(w, data.Nonce)
	w.WriteHeader(status)
	_ = consentTemplate.Execute(w, data)
}

func renderErrorPage(w http.ResponseWriter, status int, title, message string) {
	applyConsentHeaders(w, "")
	w.WriteHeader(status)
	_ = errorTemplate.Execute(w, errorPageData{Title: title, Message: message})
}
