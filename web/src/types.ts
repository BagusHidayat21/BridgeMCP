export type Lang = "id" | "en";

export type NavTab =
  | "overview"
  | "connect"
  | "workspaces"
  | "vault"
  | "playground"
  | "activity";

export interface ToolMetadata {
  name: string;
  title: string;
  access: "read" | "write" | "exec";
  summary: string;
  enabled: boolean;
  effectiveEnabled: boolean;
  blockedByReadOnly: boolean;
}

export interface ToolPolicyState {
  readOnly: boolean;
  disabledTools: string[];
}

export interface TunnelStatus {
  available: boolean;
  running: boolean;
  publicUrl: string | null;
  hostname: string | null;
  startedAt: string | null;
  lastError: string | null;
}

export interface AuditEntry {
  id: number;
  ts: string;
  event: string;
  method?: string;
  rpcMethod?: string;
  status?: number;
  durationMs?: number;
  detail?: string;
}

export interface AuditStats {
  startedAt: string;
  uptimeSec: number;
  totalRequests: number;
  blockedRequests: number;
  errorRequests: number;
}

export type AuthMode = "bearer" | "oauth" | "hybrid";

export type OAuthProviderMode = "builtin" | "external";

export interface OAuthClientSummary {
  clientId: string;
  clientName: string;
  redirectUris: string[];
  tokenEndpointAuthMethod: string;
  scopes: string[];
  dynamic: boolean;
  createdAt: string;
  lastUsedAt?: string;
}

export interface OAuthSessionSummary {
  familyId: string;
  clientId: string;
  clientName: string;
  scope: string;
  resource: string;
  createdAt: string;
  expiresAt: string;
}

export interface PendingOAuthAuthorization {
  id: string;
  clientId: string;
  clientName: string;
  redirectUri: string;
  scopes: string[];
  resource: string;
  remoteIp: string;
  createdAt: string;
  expiresAt: string;
}

export interface BuiltinOAuthState {
  keyId: string;
  clients: OAuthClientSummary[];
  sessions: OAuthSessionSummary[];
  pendingAuthorizations: PendingOAuthAuthorization[];
}

export interface OAuthState {
  mode: AuthMode;
  provider: OAuthProviderMode;
  issuer: string;
  jwksUri: string;
  audience: string;
  resourceUrl: string;
  requiredScopes: string[];
  allowDynamicRegistration: boolean;
  accessTokenTtlSec: number;
  refreshTokenTtlSec: number;
  hasOwnerSecret: boolean;
  builtin: BuiltinOAuthState;
}

export interface ApprovalPreview {
  path?: string;
  oldText?: string;
  newText?: string;
  existed?: boolean;
  entryType?: "file" | "dir";
  reason?: string;
  bin?: string;
  args?: string[];
  cwd?: string;
  timeoutMs?: number;
}

export interface PendingApproval {
  id: string;
  tool: "edit_file" | "write_file" | "delete_to_trash" | "run_command";
  summary: string;
  preview: ApprovalPreview;
  createdAt: string;
  expiresAt: string;
}

export interface ApprovalState {
  enabled: boolean;
  timeoutMs: number;
  pending: PendingApproval[];
}

export interface BackupRecord {
  id: string;
  originalPath: string | null;
  relPath: string;
  fileName: string;
  tool: "edit_file" | "write_file" | "backup_restore" | "legacy";
  previousSha256: string;
  sizeBytes: number;
  createdAt: string;
  canRestore: boolean;
}

export interface BackupPreviewData {
  record: BackupRecord;
  backupContent: string;
  currentContent: string | null;
  currentExists: boolean;
  truncated: boolean;
}

export interface TrashRecord {
  id: string;
  originalPath: string;
  relPath: string;
  itemName: string;
  entryType: "file" | "dir";
  sizeBytes: number;
  deletedAt: string;
  reason?: string;
}

export interface BridgeState {
  brand: string;
  version: string;
  baseUrl: string;
  endpoint: string;
  maskedToken: string;
  workspaceRoots: string[];
  tunnelHosts: string[];
  allowedHosts: string[];
  allowedOrigins: string[];
  oauth: OAuthState;
  approvals: ApprovalState;
  toolPolicy: ToolPolicyState;
  folderPickerAvailable: boolean;
  tunnel: TunnelStatus;
  tools: ToolMetadata[];
  stats: AuditStats;
  audit: AuditEntry[];
}
