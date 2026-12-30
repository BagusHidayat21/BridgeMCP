<div align="center">

# BridgeMCP

Konektor Web-to-Local self-hosted untuk **Model Context Protocol (MCP)** melalui Streamable HTTP, dikemas dalam satu binary Go dengan server OAuth 2.1 bawaan, system tray native, dan konsol React tertanam.

[![License: MIT](https://img.shields.io/badge/lisensi-MIT-18181b.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![MCP](https://img.shields.io/badge/MCP-Streamable%20HTTP-ea580c.svg)](https://modelcontextprotocol.io/)
[![Runtime Deps](https://img.shields.io/badge/deps%20go-1-2563eb.svg)](./go.mod)

[English](./README.md) · **Bahasa Indonesia** · [Arsitektur](./docs/ARCHITECTURE.md) · [Keamanan](./SECURITY.md) · [Kontribusi](./CONTRIBUTING.md)

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/screenshots/overview-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="./docs/screenshots/overview-light.png" />
  <img src="./docs/screenshots/overview-light.png" alt="Konsol lokal BridgeMCP" width="100%" />
</picture>

</div>

---

BridgeMCP membuka folder ruang kerja lokal ke klien MCP lewat `POST /mcp` tanpa mengunggah proyek ke layanan cloud. Seluruh backend Go, server otorisasi OAuth 2.1 bawaan, sandbox keamanan, system tray native, notifikasi/dialog OS, dan konsol React tertanam dikompilasi menjadi satu binary ringan (~8–11 MB).

- Gratis dan berlisensi MIT. Tanpa akun, tanpa telemetri, tanpa Electron, tanpa Chromium, tanpa server perantara.
- Satu dependensi Go: `fyne.io/systray` (pure-Go D-Bus di Linux, tray native di Windows/macOS).
- Saat pertama dijalankan, `.env` (`0600`) dibuat otomatis dengan token Bearer 256-bit.
- Perubahan pengaturan di konsol atau tray langsung aktif via SSE dan disimpan secara atomik ke `.env`.
- Pemakaian RAM sekitar **~10.7 MB RSS** headless (~13.4 MB RSS dengan system tray di Linux x86_64).

---

## Tangkapan Layar

<table>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/approval-modal.png" alt="Kotak persetujuan" />
      <p align="center"><strong>Kotak persetujuan.</strong> Menampilkan lokasi berkas, diff, atau perintah lengkap dengan hitung mundur sebelum dijalankan.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/connect-auth.png" alt="Layar koneksi dan autentikasi" />
      <p align="center"><strong>Koneksi &amp; Autentikasi.</strong> Banner alamat aktif, pemilih autentikasi 2 opsi (Login Otomatis OAuth 2.1 atau Token Manual), panduan klien, serta panel pengaturan lanjutan.</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/vault.png" alt="Ruang pemulihan" />
      <p align="center"><strong>Ruang Pemulihan.</strong> Cadangan sebelum edit di <code>.mcp-backups/</code> dan item terhapus di <code>.mcp-trash/</code>.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/activity.png" alt="Log aktivitas" />
      <p align="center"><strong>Aktivitas.</strong> Aliran SSE langsung berhalaman berisi panggilan MCP, permintaan yang ditolak (401/403), dan latensi.</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/workspaces.png" alt="Layar ruang kerja" />
      <p align="center"><strong>Ruang Kerja.</strong> Direktori root yang diizinkan, ditambah lewat path atau dialog folder sistem operasi.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/overview-dark.png" alt="Mode gelap" />
      <p align="center"><strong>Mode gelap.</strong> Mengikuti preferensi sistem saat awal dimuat dan menyimpan pilihan manual di <code>localStorage</code>.</p>
    </td>
  </tr>
</table>

---

## Arsitektur

```mermaid
flowchart LR
    AI["Klien MCP<br/>(Claude, Cursor, VS Code, ChatGPT, cURL)"] -->|HTTPS + Bearer / OAuth 2.1| TUNNEL["Cloudflare Tunnel<br/>(opsional)"]
    TUNNEL -->|/mcp & /oauth/*| GUARD["Penjaga HTTP & Auth<br/>(Host, Origin, SHA-256 / ES256 / JWKS)"]
    GUARD --> MCP["Server MCP Stateless<br/>(Streamable HTTP POST)"]
    MCP --> SANDBOX["Sandbox Path & Exec<br/>(realpath, tanpa shell, redaksi)"]
    SANDBOX --> HITL["Antrean Persetujuan & Hanya Baca"]
    HITL --> WS["Folder Ruang Kerja<br/>(.mcp-backups, .mcp-trash)"]

    USER["Browser Lokal / System Tray"] -->|Hanya 127.0.0.1 / ::1| UI["Konsol Tertanam & Tray<br/>(SSE, tidak lewat proxy)"]
    UI <-->|Event, consent OAuth & HITL| HITL
```

Konsol tertanam (`/`) dan `/api/dashboard/*` hanya menerima koneksi langsung dari `127.0.0.1` atau `::1` tanpa header forwarding (`CF-Connecting-IP`, `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto`, `Forwarded`, `X-Real-IP`). Setiap perubahan juga wajib menyertakan `X-BridgeMCP-Console: 1` dan `Origin` loopback yang cocok. Saat tunnel aktif, hanya `/mcp`, endpoint discovery/auth OAuth (bila mode OAuth aktif), dan ikon merek publik yang dapat diakses dari luar — konsol lokal tidak pernah terbuka ke internet.

Detail teknis ada di [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md).

---

## Mulai Cepat

### Binary siap pakai (disarankan)

Unduh binary sesuai OS dari GitHub Releases:

| Platform | File | Catatan |
| :--- | :--- | :--- |
| Linux (x64) | `bridgemcp-linux-amd64` | Binary statis (`CGO_ENABLED=0`), tray + konsol tertanam |
| Linux (ARM64) | `bridgemcp-linux-arm64` | Binary statis (`CGO_ENABLED=0`), tray + konsol tertanam |
| Windows (x64) | `bridgemcp-windows-amd64.exe` | Binary statis, ikon tray (`.ico`) + konsol tertanam |
| Windows (ARM64) | `bridgemcp-windows-arm64.exe` | Binary statis, ikon tray (`.ico`) + konsol tertanam |
| macOS (Apple Silicon) | `bridgemcp-darwin-arm64` | Tray menu bar native saat build dengan `CGO_ENABLED=1` |
| macOS (Intel) | `bridgemcp-darwin-amd64` | Tray menu bar native saat build dengan `CGO_ENABLED=1` |

Jalankan dari folder ruang kerja yang ingin dibuka:

```bash
# Linux / macOS
chmod +x bridgemcp-linux-amd64
./bridgemcp-linux-amd64
```

Di Windows, jalankan `bridgemcp-windows-amd64.exe`. BridgeMCP membuat `.env`, memunculkan ikon system tray, dan membuka `http://127.0.0.1:3847/` di browser bawaan.

> Di desktop Linux, klik ganda akan menjalankan aplikasi di **System Tray** (ikon oranye 3×3 di top bar kanan). Pasang shortcut App Menu dengan `bash scripts/install-desktop.sh`.

### Flag CLI

```bash
./bridgemcp --version               # Tampilkan versi, OS/arch, dukungan tray, commit
./bridgemcp --port 4000             # Override MCP_PORT (0 untuk port acak)
./bridgemcp --host 127.0.0.1        # Override MCP_HOST
./bridgemcp --env ./custom.env      # Path file .env khusus
./bridgemcp --headless --no-open    # Mode server saja (tanpa tray/dialog/browser)
./bridgemcp --web-dir ./web/dist    # Sajikan UI dari disk alih-alih aset tertanam
```

### Build dari source

Membutuhkan **Go >= 1.24** (serta **Node.js 24 / pnpm 10** hanya bila ingin build ulang UI konsol React di `web/dist`).

```bash
make build      # Hasilkan ./bridgemcp (tray native + konsol tertanam)
make build-all  # Cross-compile 6 binary OS/arch ke dist/go/
```

---

## Kompatibilitas Klien

| Klien | Transport / Auth | Status | Catatan |
| :--- | :--- | :--- | :--- |
| Claude Code / Claude Desktop | Streamable HTTP | Jalan | Pakai cuplikan JSON MCP di **Koneksi & Autentikasi**. |
| Cursor / Windsurf / Cline | Streamable HTTP | Jalan | Isi URL endpoint dan `Authorization: Bearer <token>`. |
| VS Code (Copilot MCP) | Streamable HTTP | Jalan | Pakai cuplikan JSON MCP. |
| Bruno / Postman / cURL | `POST /mcp` | Jalan | Wajib header `Accept: application/json, text/event-stream`. |
| Claude.ai (Custom Connectors) | Remote MCP + OAuth 2.1 | Didukung | Langsung jalan dengan server OAuth 2.1 bawaan (atau IdP eksternal) via HTTPS. |
| ChatGPT (Remote MCP) | Remote MCP + OAuth 2.1 | Didukung | Butuh HTTPS stabil (Named Tunnel) dan OAuth 2.1 (bawaan atau IdP eksternal). |
| Antarmuka web Gemini | N/A | Tidak didukung | Belum ada form remote MCP kustom. Gunakan Gemini CLI, API, atau ADK. |
| Klien legacy HTTP+SSE (`GET`) | SSE lama | Tidak didukung | Hanya stateless `POST /mcp`. `GET /mcp` mengembalikan `405`. |

### Uji cepat dengan cURL

```bash
curl -X POST "http://127.0.0.1:3847/mcp" \
  -H "Authorization: Bearer <TOKEN_MCP_KAMU>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

Header `Content-Type: application/json` dan `Accept: application/json, text/event-stream` wajib sesuai spesifikasi Streamable HTTP.

---

## Daftar Alat MCP

| Alat | Akses | Perilaku |
| :--- | :--- | :--- |
| `list_files` | Baca | Menampilkan isi folder di dalam root yang diizinkan (melewati `node_modules`, `.git`, symlink, dan file sensitif). |
| `read_file` | Baca | Membaca potongan baris (berkas reguler maks 10 MiB) lengkap dengan nomor baris dan hash SHA-256. |
| `edit_file` | Tulis | Mengganti potongan teks unik dengan cadangan `.mcp-backups/`, mempertahankan izin berkas, dan kunci SHA-256 opsional. |
| `write_file` | Tulis | Membuat atau menimpa berkas secara atomik dengan cadangan `.mcp-backups/` dan kunci SHA-256 opsional. |
| `delete_to_trash` | Tulis | Memindahkan berkas/folder ke `.mcp-trash/` alih-alih menghapus permanen. |
| `search_code` | Baca | Mencari teks/regex via `rg` dengan cadangan pure-Go yang mengecualikan berkas sensitif. |
| `run_command` | Eksekusi | Menjalankan binary dari daftar izin (`git`, `rg`, `fd`, `fdfind`, `pnpm`, `tsc`, `node`) tanpa shell. |

---

## Model Keamanan dan Batasannya

Yang sudah diterapkan:

- **Isolasi konsol.** Cek socket loopback (`127.0.0.1` / `::1`), tolak header proxy (`X-Forwarded-*`, `CF-Connecting-IP`, `Forwarded`, `X-Real-IP`), wajib `X-BridgeMCP-Console: 1`, cocokkan `Origin` loopback pada mutasi, serta `X-Frame-Options: DENY` dan CSP pada HTML konsol.
- **Autentikasi & OAuth 2.1 bawaan.** Perbandingan digest SHA-256 constant-time (`crypto/subtle.ConstantTimeCompare`) untuk token Bearer statis. Server OAuth 2.1 bawaan menerbitkan JWT asimetris `ES256` dari kunci `0600` di `.mcp-oauth/`, menerapkan PKCE `S256`, Dynamic Client Registration (RFC 7591, maks 10 redirect URI), halaman consent dengan CSRF cookie + CSP nonce, rotasi refresh token sekali pakai dengan pencabutan otomatis saat reuse, penghangusan kode otorisasi saat validasi gagal, pencabutan RFC 7009, dan rate limiting per-IP. Mode OAuth eksternal + JWKS memvalidasi JWT asimetris (`RS*`, `PS*`, `ES*`, `EdDSA`) via stdlib Go (`HS*` dan `alg: none` ditolak).
- **Validasi Host dan CORS.** Daftar izin `Host` ketat (anti-DNS rebinding) dan `Origin` exact-match pada `/mcp` (tanpa wildcard `*`).
- **Sandbox path.** Resolusi symlink dengan `filepath.EvalSymlinks` (naik ke ancestor terdekat untuk berkas baru) dan cek batas via `filepath.Rel`. Validasi berkas reguler maks 10 MiB dan memblokir `.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`/`id_ed25519`, `*.pem`, `*.key`, `.npmrc`, serta `.aws/credentials`.
- **Eksekusi perintah.** `exec.CommandContext` langsung (tanpa shell), daftar izin binary, penjaga flag (`git -c/--config-env/--upload-pack/--exec`, `node -e/-p/-r/--import/--loader`), environment terfilter, maks 3 proses bersamaan, timeout + `WaitDelay`, batas output 256 KB per stream, serta redaksi token, secret `bmcp_*`, JWT, dan URI database.
- **Pemulihan dan persetujuan.** Mode Hanya Baca, sakelar per alat, popup persetujuan realtime di konsol (dengan fallback dialog OS native yang aman dari injeksi bila tidak ada tab konsol terbuka), cadangan otomatis dengan metadata sidecar, dan folder sampah.

Detail lengkap dan cara pelaporan celah keamanan ada di [SECURITY.md](./SECURITY.md).

---

## Pengaturan OAuth 2.1 (Opsional)

Mode bawaan adalah `MCP_AUTH_MODE=bearer`. Pilih **Login Otomatis (OAuth 2.1)** atau `hybrid` di **Koneksi & Autentikasi** (atau `.env`) untuk mengaktifkan `/.well-known/oauth-protected-resource` dan `/.well-known/oauth-authorization-server`.

- **Server OAuth 2.1 Bawaan (default):** Tidak butuh IdP eksternal. Mendukung Dynamic Client Registration (RFC 7591), PKCE `S256`, halaman izin browser (bisa disetujui 1 klik di konsol lokal), pencabutan sesi, dan rotasi kunci penandatangan ES256.
- **IdP Eksternal (opsional):** Tersedia templat siap pakai untuk **Cloudflare Access**, **Supabase Auth**, dan **Auth0**.

---

## Docker

```bash
export MCP_AUTH_TOKEN="$(openssl rand -hex 32)"
export HOST_WORKSPACE_DIR="/path/to/your/workspace"
docker compose up -d --build
```

Image Docker menjalankan binary statis Go mode `--headless --no-open` di atas Alpine bersama `git`, `ripgrep`, dan `ca-certificates`.

---

## Penggunaan Memori

Diukur di Linux x86_64:

- Binary Go (`./bridgemcp --headless --no-open`): **~10.7 MB RSS** (`~2.2 MB` heap/anon, `~8.5 MB` file/shared, `0 MB` swap)
- Binary Go dengan system tray native (`./bridgemcp`): **~13.4 MB RSS**

---

## Pengembangan

```bash
pnpm --dir web typecheck  # Periksa tipe konsol React
make build-ui             # Bangun UI konsol ke web/dist/
make vet                  # Jalankan go vet ./...
make test                 # Jalankan go test -race -count=1 ./...
make build                # Build ./bridgemcp untuk OS/arch saat ini
make build-all            # Build 6 binary OS/arch ke dist/go/
```

## Lisensi

[MIT](./LICENSE)
