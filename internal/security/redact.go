package security

import "regexp"

var (
	tokenRE  = regexp.MustCompile(`\b(ghp|gho|ghs|ghu|github_pat|sk|pk)_[A-Za-z0-9_-]{16,}\b`)
	bmcpRE   = regexp.MustCompile(`\bbmcp_(?:sec|rt|code|cli)_[A-Za-z0-9]{16,}\b`)
	hex64RE  = regexp.MustCompile(`\b[0-9a-fA-F]{64}\b`)
	dbURIRE  = regexp.MustCompile(`(?i)(postgres(?:ql)?|mysql|redis|mongodb(?:\+srv)?)://[^:\s]+:[^@\s]+@`)
	bearerRE = regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._-]{20,}`)
	jwtRE    = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`)
)

// RedactSecrets masks common API keys, BridgeMCP internal tokens, 64-char hex tokens, database credentials, Bearer tokens, and JWTs.
func RedactSecrets(s string) string {
	s = tokenRE.ReplaceAllString(s, "[REDACTED_TOKEN]")
	s = bmcpRE.ReplaceAllString(s, "[REDACTED_BMCP_SECRET]")
	s = hex64RE.ReplaceAllString(s, "[REDACTED_HEX_TOKEN]")
	s = dbURIRE.ReplaceAllString(s, "${1}://[REDACTED]@")
	s = bearerRE.ReplaceAllString(s, "Bearer [REDACTED]")
	s = jwtRE.ReplaceAllString(s, "[REDACTED_JWT]")
	return s
}
