#!/usr/bin/env bash
set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="${HOME}/.local/share/applications"
ICON_DIR="${HOME}/.local/share/icons/hicolor/scalable/apps"

mkdir -p "$APP_DIR" "$ICON_DIR"

cp "${PROJECT_DIR}/web/public/favicon.svg" "${ICON_DIR}/bridgemcp.svg"

cat > "${APP_DIR}/bridgemcp.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=BridgeMCP
Comment=Lightweight, hardened Web-to-Local MCP Connector
Path=${PROJECT_DIR}
Exec="${PROJECT_DIR}/bridgemcp"
Icon=bridgemcp
Terminal=false
Categories=Development;Utility;
StartupNotify=false
EOF

chmod +x "${PROJECT_DIR}/bridgemcp" "${APP_DIR}/bridgemcp.desktop"
update-desktop-database "$APP_DIR" >/dev/null 2>&1 || true

echo "[BridgeMCP] Shortcut aplikasi berhasil dipasang di ${APP_DIR}/bridgemcp.desktop"
echo "[BridgeMCP] Kamu sekarang bisa mencari 'BridgeMCP' langsung dari App Menu!"
