package dashboard

import (
	"fmt"
	"slices"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/mcp"
	"bridgemcp/internal/oauthserver"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tunnel"
	"bridgemcp/internal/version"
)

// ToolState mirrors web/src/types.ts ToolMetadata.
type ToolState struct {
	Name              string `json:"name"`
	Title             string `json:"title"`
	Access            string `json:"access"`
	Summary           string `json:"summary"`
	Enabled           bool   `json:"enabled"`
	EffectiveEnabled  bool   `json:"effectiveEnabled"`
	BlockedByReadOnly bool   `json:"blockedByReadOnly"`
}

// OAuthState mirrors web/src/types.ts OAuthState.
type OAuthState struct {
	Mode                     config.AuthMode            `json:"mode"`
	Provider                 config.OAuthProviderMode   `json:"provider"`
	Issuer                   string                     `json:"issuer"`
	JwksURI                  string                     `json:"jwksUri"`
	Audience                 string                     `json:"audience"`
	ResourceURL              string                     `json:"resourceUrl"`
	RequiredScopes           []string                   `json:"requiredScopes"`
	AllowDynamicRegistration bool                       `json:"allowDynamicRegistration"`
	AccessTokenTTLSec        int64                      `json:"accessTokenTtlSec"`
	RefreshTokenTTLSec       int64                      `json:"refreshTokenTtlSec"`
	HasOwnerSecret           bool                       `json:"hasOwnerSecret"`
	Builtin                  oauthserver.ServerSnapshot `json:"builtin"`
}

// ApprovalState mirrors web/src/types.ts ApprovalState.
type ApprovalState struct {
	Enabled   bool               `json:"enabled"`
	TimeoutMs int                `json:"timeoutMs"`
	Pending   []approval.Pending `json:"pending"`
}

// BridgeState mirrors web/src/types.ts BridgeState exactly (zero nil slices).
type BridgeState struct {
	Brand                 string                  `json:"brand"`
	Version               string                  `json:"version"`
	BaseURL               string                  `json:"baseUrl"`
	Endpoint              string                  `json:"endpoint"`
	MaskedToken           string                  `json:"maskedToken"`
	WorkspaceRoots        []string                `json:"workspaceRoots"`
	TunnelHosts           []string                `json:"tunnelHosts"`
	AllowedHosts          []string                `json:"allowedHosts"`
	AllowedOrigins        []string                `json:"allowedOrigins"`
	OAuth                 OAuthState              `json:"oauth"`
	Approvals             ApprovalState           `json:"approvals"`
	ToolPolicy            config.ToolPolicyConfig `json:"toolPolicy"`
	FolderPickerAvailable bool                    `json:"folderPickerAvailable"`
	Tunnel                tunnel.Status           `json:"tunnel"`
	Tools                 []ToolState             `json:"tools"`
	Stats                 audit.Stats             `json:"stats"`
	Audit                 []audit.Entry           `json:"audit"`
}

func nonNilSlice[T any](in []T) []T {
	if in == nil {
		return make([]T, 0)
	}
	return in
}

func buildOAuthState(oauth config.OAuthConfig, oauthSrv *oauthserver.Server) OAuthState {
	builtin := oauthserver.ServerSnapshot{
		Clients:               make([]oauthserver.ClientSummary, 0),
		Sessions:              make([]oauthserver.SessionSummary, 0),
		PendingAuthorizations: make([]oauthserver.PendingAuthSummary, 0),
	}
	if oauthSrv != nil {
		builtin = oauthSrv.Snapshot()
	}
	return OAuthState{
		Mode:                     oauth.Mode,
		Provider:                 oauth.Provider,
		Issuer:                   oauth.Issuer,
		JwksURI:                  oauth.JwksURI,
		Audience:                 oauth.Audience,
		ResourceURL:              oauth.ResourceURL,
		RequiredScopes:           nonNilSlice(oauth.RequiredScopes),
		AllowDynamicRegistration: oauth.AllowDynamicRegistration,
		AccessTokenTTLSec:        oauth.AccessTokenTTLSec,
		RefreshTokenTTLSec:       oauth.RefreshTokenTTLSec,
		HasOwnerSecret:           oauth.OwnerSecret != "",
		Builtin:                  builtin,
	}
}

// BuildState constructs the full dashboard snapshot matching web/src/types.ts.
func BuildState(
	snap config.Snapshot,
	boundPort int,
	auditStore *audit.Store,
	approvals *approval.Manager,
	oauthSrv *oauthserver.Server,
	tunnelMgr *tunnel.Manager,
	folderPickerAvailable bool,
) BridgeState {
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", boundPort)
	tools := make([]ToolState, 0, len(mcp.RegisteredTools))
	for _, meta := range mcp.RegisteredTools {
		enabled := !slices.Contains(snap.ToolPolicy.DisabledTools, meta.Name)
		blockedRO := snap.ToolPolicy.ReadOnly && config.MutatingTools[meta.Name]
		tools = append(tools, ToolState{
			Name:              meta.Name,
			Title:             meta.Title,
			Access:            meta.Access,
			Summary:           meta.Summary,
			Enabled:           enabled,
			EffectiveEnabled:  enabled && !blockedRO,
			BlockedByReadOnly: blockedRO,
		})
	}

	return BridgeState{
		Brand:          version.Brand,
		Version:        version.Version,
		BaseURL:        baseURL,
		Endpoint:       baseURL + "/mcp",
		MaskedToken:    security.MaskToken(snap.AuthToken),
		WorkspaceRoots: nonNilSlice(snap.WorkspaceRoots),
		TunnelHosts:    nonNilSlice(snap.TunnelHosts),
		AllowedHosts:   nonNilSlice(snap.AllowedHosts),
		AllowedOrigins: nonNilSlice(snap.AllowedOrigins),
		OAuth:          buildOAuthState(snap.OAuth, oauthSrv),
		Approvals: ApprovalState{
			Enabled:   snap.Approvals.Enabled,
			TimeoutMs: snap.Approvals.TimeoutMs,
			Pending:   nonNilSlice(approvals.ListPending()),
		},
		ToolPolicy: config.ToolPolicyConfig{
			ReadOnly:      snap.ToolPolicy.ReadOnly,
			DisabledTools: nonNilSlice(snap.ToolPolicy.DisabledTools),
		},
		FolderPickerAvailable: folderPickerAvailable,
		Tunnel:                tunnelMgr.Status(),
		Tools:                 tools,
		Stats:                 auditStore.Stats(),
		Audit:                 nonNilSlice(auditStore.Recent(100)),
	}
}
