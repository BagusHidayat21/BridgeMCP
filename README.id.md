<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/banner-dark.svg" />
    <img src="./docs/assets/banner-light.svg" alt="BridgeMCP — Konektor MCP Web-to-Local Self-Hosted" width="100%" />
  </picture>

  <h3>Berikan akses lokal yang aman ke AI Web &amp; Lokal — tanpa melepas kendali atas komputermu.</h3>

  <p>
    Satu <strong>binary Go ~9 MB</strong> yang menyatukan server MCP Streamable HTTP, server otorisasi OAuth 2.1 bawaan,<br />
    system tray native, dan konsol React tertanam — <strong>tanpa Electron, tanpa relay cloud, tanpa telemetri.</strong>
  </p>

  <p>
    <a href="https://github.com/BagusHidayat21/BridgeMCP/releases"><img src="https://img.shields.io/github/v/release/BagusHidayat21/BridgeMCP?style=flat-square&color=ea580c&label=rilis" alt="Rilis Terbaru" /></a>
    <a href="https://github.com/BagusHidayat21/BridgeMCP/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/BagusHidayat21/BridgeMCP/ci.yml?style=flat-square&label=CI" alt="Status CI" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24+" /></a>
    <a href="https://modelcontextprotocol.io/"><img src="https://img.shields.io/badge/MCP-Streamable%20HTTP-ea580c?style=flat-square" alt="MCP Streamable HTTP" /></a>
    <a href="./go.mod"><img src="https://img.shields.io/badge/Deps%20Go-1-2563eb?style=flat-square" alt="Runtime Deps" /></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/Lisensi-MIT-18181b?style=flat-square" alt="License: MIT" /></a>
  </p>

  <p>
    <a href="#2-instalasi"><strong>Instalasi</strong></a> ·
    <a href="#3-panduan-pengguna">Panduan Cepat</a> ·
    <a href="#7-keamanan">Keamanan</a> ·
    <a href="#9-arsitektur">Arsitektur</a>
    &nbsp;&nbsp;|&nbsp;&nbsp;
    <a href="./README.md">English</a> · <strong>Bahasa Indonesia</strong>
  </p>
</div>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/screenshots/id/overview-dark.png" />
  <img src="./docs/screenshots/id/overview-light.png" alt="Konsol lokal BridgeMCP" width="100%" />
</picture>

<br />

| Satu Binary | Sangat Ringan | Keamanan Berlapis | 100% Lokal |
| :---: | :---: | :---: | :---: |
| **~8–11 MB** untuk Win, macOS & Linux | **~10.7 MB RAM** · Tanpa Electron | **OAuth 2.1**, HITL & Sandbox Path | **Tanpa Relay**, Tanpa Akun, Tanpa Telemetri |

---

## Daftar Isi

1. [Gambaran Umum](#1-gambaran-umum)
2. [Instalasi](#2-instalasi)
3. [Panduan Pengguna](#3-panduan-pengguna)
4. [Kompatibilitas Klien](#4-kompatibilitas-klien)
5. [Konfigurasi](#5-konfigurasi)
6. [Alat MCP dan API](#6-alat-mcp-dan-api)
7. [Keamanan](#7-keamanan)
8. [Kendala Umum](#8-kendala-umum)
9. [Arsitektur](#9-arsitektur)
10. [Pengembangan](#10-pengembangan)

## 1. Gambaran Umum

BridgeMCP membuka folder lokal ke klien MCP lewat `POST /mcp` tanpa memindahkan file ke layanan cloud.

- Gratis dan berlisensi MIT. Tanpa akun, telemetri, Electron, Chromium, atau server perantara.
- Satu binary (~8–11 MB) untuk Windows, macOS, dan Linux.
- Satu dependensi Go: `fyne.io/systray`.
- Saat pertama dijalankan, `.env` (`0600`) dibuat dengan token Bearer 256-bit.
- Perubahan di konsol atau tray langsung aktif dan disimpan ke `.env`.
- RAM sekitar 10.7 MB RSS headless dan 13.4 MB dengan system tray (Linux x86_64).

## 2. Instalasi

### Binary siap pakai (disarankan)

Unduh file sesuai komputermu dari GitHub Releases:

| Komputer | File |
| :--- | :--- |
| Windows x64 (kebanyakan PC) | `bridgemcp-windows-amd64.exe` |
| Windows ARM64 | `bridgemcp-windows-arm64.exe` |
| macOS, chip Apple | `bridgemcp-darwin-arm64` |
| macOS, chip Intel | `bridgemcp-darwin-amd64` |
| Linux x64 | `bridgemcp-linux-amd64` |
| Linux ARM64 | `bridgemcp-linux-arm64` |

Pasang binary di direktori aplikasi standar. Folder proyek yang dapat diakses AI diatur langsung dari tab **Ruang Kerja**.

**Windows:**

1. Buat folder `%LOCALAPPDATA%\BridgeMCP\` lalu pindahkan file `.exe` ke sana dan ubah namanya menjadi `bridgemcp.exe`.
2. Klik dua kali `bridgemcp.exe` (opsional: buat shortcut ke Start Menu atau Desktop). Kalau muncul SmartScreen, klik **More info → Run anyway**.

Konfigurasi (`.env`) otomatis disimpan di samping `bridgemcp.exe`. Tambahkan `%LOCALAPPDATA%\BridgeMCP` ke `PATH` user bila ingin menjalankan `bridgemcp` dari Terminal.

**macOS:** lewat Terminal (Mac Intel pakai `bridgemcp-darwin-amd64`):

```bash
mkdir -p ~/.local/bin ~/.config/bridgemcp
mv ~/Downloads/bridgemcp-darwin-arm64 ~/.local/bin/bridgemcp
chmod +x ~/.local/bin/bridgemcp
~/.local/bin/bridgemcp --env ~/.config/bridgemcp/.env
```

Tambahkan `~/.local/bin` ke `PATH` (atau pindahkan ke `/usr/local/bin/bridgemcp`) agar `bridgemcp` bisa dijalankan dari mana saja. Kalau diblokir, buka **System Settings → Privacy & Security**, lalu klik **Open Anyway**.

**Linux:** (arsitektur ARM pakai `bridgemcp-linux-arm64`):

```bash
mkdir -p ~/.local/bin ~/.config/bridgemcp
mv ~/Downloads/bridgemcp-linux-amd64 ~/.local/bin/bridgemcp
chmod +x ~/.local/bin/bridgemcp
~/.local/bin/bridgemcp --env ~/.config/bridgemcp/.env
```

Pastikan `~/.local/bin` ada di `PATH` agar `bridgemcp` bisa dijalankan dari mana saja. Di desktop Linux, BridgeMCP berjalan di system tray (ikon oranye 3×3); pasang shortcut menu aplikasi dengan `bash scripts/install-desktop.sh` dari repository.

Lewati peringatan keamanan OS hanya untuk file dari halaman GitHub Releases resmi.

### Docker

```bash
export MCP_AUTH_TOKEN="$(openssl rand -hex 32)"
export HOST_WORKSPACE_DIR="/path/to/your/workspace"
docker compose up -d --build
```

Container menjalankan Alpine headless berisi `git`, `ripgrep`, dan `ca-certificates`.

> **Akses tulis di Docker:** `docker-compose.yml` bawaan berjalan dalam mode Hanya Baca, karena konsol hanya menerima koneksi loopback sehingga permintaan tulis tidak bisa disetujui lewat port mapping standar. Untuk mengizinkan tulis tanpa persetujuan (hanya klien tepercaya):
>
> ```bash
> export MCP_READ_ONLY=false MCP_REQUIRE_APPROVAL=false
> docker compose up -d
> ```

### Build dari source

Butuh Go 1.24+. Node.js 24 dan pnpm 10 hanya untuk build ulang konsol.

```bash
make build      # ./bridgemcp untuk komputer ini
make build-all  # 6 binary OS/arch di dist/go/
```

## 3. Panduan Pengguna

### Langkah 1: Buka konsol

BridgeMCP membuka `http://127.0.0.1:3847/` di browser. Ganti bahasa atau tema dari bar atas.

### Langkah 2: Pilih folder

1. Buka **Ruang Kerja**.
2. Klik **Pilih Folder**, atau ketik lokasinya lalu klik **Tambah** untuk menambahkan folder proyek yang ingin diakses AI.
3. Hapus folder bawaan saat pertama jalan (atau folder lain yang tidak perlu diakses AI).

![Ruang Kerja](./docs/screenshots/id/workspaces.png)

### Langkah 3: Atur tingkat keamanan

| AI boleh | Pengaturan |
| :--- | :--- |
| Hanya membaca | Nyalakan **Hanya Baca** |
| Mengubah, tapi izin dulu (bawaan) | Biarkan **Persetujuan** aktif |
| Mengubah tanpa izin | Matikan keduanya (hanya klien tepercaya) |

Saat Persetujuan aktif, periksa file atau perintah di kotak yang muncul, lalu klik **Setujui** atau **Tolak**. Permintaan yang tidak dijawab ditolak setelah 60 detik.

![Kotak persetujuan](./docs/screenshots/id/approval-modal.png)

### Langkah 4: Hubungkan aplikasi AI

Buka **Koneksi & Autentikasi**.

![Koneksi dan Autentikasi](./docs/screenshots/id/connect-auth.png)

**Aplikasi di komputer ini** (Claude Code, Cursor, VS Code):

1. Pilih **Kunci Akses (Token Statis)**.
2. Di **Panduan Hubungkan**, buka tab **Editor**.
3. Klik **Salin Konfigurasi**, lalu tempel di pengaturan MCP aplikasimu.
4. Restart aplikasinya.

**AI web** (Claude, ChatGPT, Gemini):

1. Siapkan alamat HTTPS publik: **Quick Tunnel** untuk coba-coba, atau **Domain Kustom** (Named Tunnel) untuk harian. ChatGPT butuh Domain Kustom.
2. Pilih **Login Otomatis (OAuth)**.
3. Salin **Alamat Server MCP** ke pengaturan Connector / MCP aplikasi AI.
4. Saat diminta, klik **Izinkan**.

### Langkah 5: Uji koneksi

1. Buka **Uji Coba**, pilih `list_files`, lalu klik **Jalankan**.
2. Minta ke aplikasi AI: "Tampilkan daftar file di ruang kerjaku."

![Uji Coba](./docs/screenshots/id/playground.png)

### Langkah 6: Batalkan perubahan

1. Buka **Pemulihan**.
2. File diubah: di **Cadangan**, klik **Perbandingan**, lalu **Batalkan**.
3. File dihapus: di **Sampah**, klik **Pulihkan**.

![Pemulihan](./docs/screenshots/id/vault.png)

### Langkah 7: Pantau aktivitas

Buka **Aktivitas** untuk melihat tiap permintaan dan latensinya. Pakai filter **Diblokir** untuk yang ditolak.

![Aktivitas](./docs/screenshots/id/activity.png)

## 4. Kompatibilitas Klien

| Klien | Transport / Auth | Status | Catatan |
| :--- | :--- | :--- | :--- |
| Claude Code / Claude Desktop | Streamable HTTP | Jalan | Pakai konfigurasi JSON dari **Koneksi & Autentikasi** |
| Cursor / Windsurf / Cline | Streamable HTTP | Jalan | Isi URL dan `Authorization: Bearer <token>` |
| VS Code (Copilot MCP) | Streamable HTTP | Jalan | Pakai konfigurasi JSON |
| Bruno / Postman / cURL | `POST /mcp` | Jalan | Butuh header `Accept` di bawah |
| Claude.ai (Custom Connectors) | Remote MCP + OAuth 2.1 | Didukung | OAuth bawaan atau eksternal lewat HTTPS |
| ChatGPT (Remote MCP) | Remote MCP + OAuth 2.1 | Didukung | Butuh alamat HTTPS stabil |
| Gemini | Remote MCP + OAuth 2.1 / Streamable HTTP | Didukung | Sudah diuji; dukungan berbeda antar klien Gemini |
| HTTP+SSE lama (`GET`) | SSE | Tidak didukung | `GET /mcp` mengembalikan `405` |

## 5. Konfigurasi

### Flag CLI

| Flag | Fungsi |
| :--- | :--- |
| `--version` | Tampilkan versi, OS/arch, dukungan tray, commit |
| `--port 4000` | Ganti `MCP_PORT` (`0` memilih port kosong) |
| `--host 127.0.0.1` | Ganti `MCP_HOST` |
| `--env ./custom.env` | Pakai file `.env` lain |
| `--headless` | Tanpa system tray atau dialog OS |
| `--no-open` | Jangan buka browser |
| `--web-dir ./web/dist` | Sajikan konsol dari disk |

### Variabel lingkungan

| Variabel | Bawaan | Keterangan |
| :--- | :--- | :--- |
| `MCP_HOST` | `127.0.0.1` | Alamat bind (`0.0.0.0` hanya di Docker dengan port mapping loopback) |
| `MCP_PORT` | `3847` | Port server |
| `MCP_WORKSPACE_ROOTS` | folder saat ini | Folder yang diizinkan, dipisah koma |
| `MCP_AUTH_MODE` | `bearer` | `bearer`, `oauth`, atau `hybrid` |
| `MCP_AUTH_TOKEN` | dibuat otomatis | Token Bearer, minimal 32 karakter |
| `MCP_REQUIRE_APPROVAL` | `true` | Minta izin sebelum alat tulis dan eksekusi jalan |
| `MCP_APPROVAL_TIMEOUT_MS` | `60000` | Tolak permintaan yang tidak dijawab |
| `MCP_READ_ONLY` | `false` | Matikan `edit_file`, `write_file`, `delete_to_trash`, `run_command` |
| `MCP_DISABLED_TOOLS` | kosong | Alat yang dimatikan, dipisah koma |
| `MCP_ALLOWED_ORIGINS` | `http://localhost:3000` | Daftar `Origin` browser yang persis cocok |
| `MCP_TUNNEL_HOSTS` | kosong | Nilai `Host` remote yang diizinkan |
| `MCP_AUTO_OPEN` | `true` | Buka browser saat mulai |
| `MCP_OAUTH_PROVIDER` | `builtin` | `builtin` atau `external` |
| `MCP_OAUTH_ALLOW_DCR` | `true` | Dynamic Client Registration |
| `MCP_OAUTH_ACCESS_TTL_SEC` | `3600` | Masa berlaku access token, `300`–`86400` |
| `MCP_OAUTH_REFRESH_TTL_SEC` | `2592000` | Masa berlaku refresh token, `3600`–`7776000` |
| `MCP_OAUTH_OWNER_SECRET` | token Bearer | Passphrase halaman consent |
| `MCP_OAUTH_DATA_DIR` | `.mcp-oauth` di samping `.env` | Kunci tanda tangan dan state OAuth |
| `MCP_OAUTH_ISSUER` | otomatis | URL issuer |
| `MCP_OAUTH_JWKS_URI` | otomatis | Endpoint JWKS untuk `external` |
| `MCP_OAUTH_JWKS_TTL_MS` | `300000` | Lama cache JWKS |
| `MCP_OAUTH_CLOCK_SKEW_SEC` | `30` | Toleransi selisih waktu token |
| `MCP_OAUTH_AUDIENCE` | URL resource | Klaim `aud` yang diharapkan |
| `MCP_OAUTH_RESOURCE_URL` | URL request | URL resource kanonik |
| `MCP_OAUTH_SCOPES` | kosong | Scope wajib |

Docker Compose juga membaca `HOST_WORKSPACE_DIR` (bawaan `./`), yaitu folder host yang dipasang di `/workspace`.

### OAuth 2.1 (opsional)

Bawaannya token Bearer statis. Pilih **Login Otomatis (OAuth)** atau `hybrid` untuk mengaktifkan `/.well-known/oauth-protected-resource` dan `/.well-known/oauth-authorization-server`.

- **Server bawaan (default):** tanpa penyedia identitas eksternal. Mendukung Dynamic Client Registration, PKCE `S256`, consent di browser, pencabutan sesi, dan rotasi kunci ES256.
- **Penyedia eksternal:** templat untuk Cloudflare Access (`RS256`, `/cdn-cgi/access/certs`, AUD tag), Supabase Auth (`ES256`/`RS256`; `HS256` ditolak), dan Auth0 (API Identifier sama dengan URL `/mcp`).

## 6. Alat MCP dan API

| Alat | Akses | Perilaku |
| :--- | :--- | :--- |
| `list_files` | Baca | Daftar isi ruang kerja; melewati `node_modules`, `.git`, symlink, file sensitif |
| `read_file` | Baca | Baca per baris hingga 10 MiB, dengan hash SHA-256 |
| `search_code` | Baca | Cari teks/regex via `rg`, dengan cadangan Go |
| `edit_file` | Tulis | Ganti potongan unik, dengan cadangan dan kunci hash opsional |
| `write_file` | Tulis | Buat/timpa secara atomik, dengan cadangan dan kunci hash opsional |
| `delete_to_trash` | Tulis | Pindahkan ke `.mcp-trash/` |
| `run_command` | Eksekusi | Tanpa shell; hanya `git`, `rg`, `fd`, `fdfind`, `pnpm`, `tsc`, `node` bila terpasang |

Cek kesehatan: `GET /health`. Uji cepat:

```bash
curl -X POST "http://127.0.0.1:3847/mcp" \
  -H "Authorization: Bearer <TOKEN_MCP_KAMU>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## 7. Keamanan

- **Isolasi konsol:** hanya loopback (`127.0.0.1` / `::1`), header proxy ditolak, perubahan wajib `X-BridgeMCP-Console: 1` dan `Origin` loopback, `X-Frame-Options: DENY`, dan CSP.
- **Autentikasi:** perbandingan digest SHA-256 constant-time (`crypto/subtle.ConstantTimeCompare`). OAuth bawaan menerbitkan JWT `ES256` dari kunci `0600` di `.mcp-oauth/`, dengan PKCE `S256`, Dynamic Client Registration (RFC 7591, maks 10 redirect URI), halaman consent dengan CSRF cookie dan CSP nonce, rotasi refresh token sekali pakai dengan pencabutan saat dipakai ulang, penghangusan auth code saat validasi gagal, pencabutan RFC 7009, dan rate limit sliding-window per IP. Mode eksternal memverifikasi JWT asimetris (`RS*`, `PS*`, `ES*`, `EdDSA`) lewat JWKS; `HS*` dan `none` ditolak.
- **Host dan CORS:** daftar `Host` ketat untuk mencegah DNS rebinding dan `Origin` exact-match pada `/mcp`.
- **Sandbox path:** symlink diresolusi dan batas folder dicek. `.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`, `id_ed25519`, `*.pem`, `*.key`, `.npmrc`, dan `.aws/credentials` diblokir.
- **Eksekusi perintah:** tanpa shell, daftar izin binary, flag berbahaya diblokir (`git -c/--config-env/--upload-pack/--exec`, `node -e/-p/-r/--import/--loader`), environment terfilter, maks 3 proses, timeout, batas output 256 KB, dan penyamaran secret.
- **Pemulihan:** mode Hanya Baca, sakelar per alat, kotak persetujuan (dialog OS bila tidak ada tab konsol), cadangan, dan sampah.

**Batasan sebelum `/mcp` dibuka ke publik:**

- Rate limit hanya untuk `/oauth/*`; `/mcp` mengandalkan autentikasi serta batas ukuran dan konkurensi.
- `node` dan `pnpm` tetap bisa menjalankan script di ruang kerja. Biarkan persetujuan atau Hanya Baca aktif untuk klien yang belum sepenuhnya dipercaya.
- Quick Tunnel tidak punya jaminan uptime. Pakai Named Tunnel untuk jangka panjang.

Pelaporan celah keamanan: lihat [SECURITY.md](./SECURITY.md).

## 8. Kendala Umum

| Masalah | Solusi |
| :--- | :--- |
| Konsol tidak bisa dibuka | Pastikan BridgeMCP berjalan dan buka alamatnya di komputer yang sama |
| `401` | Salin ulang konfigurasi; token lama langsung tidak berlaku setelah diganti |
| `403 invalid Host header` | Tambahkan domain di **Pengaturan Lanjutan → Jaringan & Domain** atau `MCP_TUNNEL_HOSTS` |
| `405` | Pakai `POST /mcp`, bukan `GET` |
| `406` | Tambahkan `Accept: application/json, text/event-stream` |
| `415` | Tambahkan `Content-Type: application/json` |
| `NXDOMAIN` / `1016` | Restart Quick Tunnel atau pakai Named Tunnel (Service URL tanpa garis miring di akhir) |
| Permintaan tulis timeout | Setujui di konsol; tanpa sesi desktop tidak ada dialog OS |
| AI tidak bisa mengubah file | Matikan **Hanya Baca** dan pastikan alatnya aktif di **Ringkasan** |

## 9. Arsitektur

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

Tunnel hanya membuka `/mcp`, endpoint OAuth (bila aktif), dan ikon merek, tidak pernah konsol. Detail: [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md).

## 10. Pengembangan

```bash
pnpm --dir web typecheck                   # Periksa tipe konsol
make build-ui                              # Build konsol ke web/dist/
make vet                                   # go vet ./...
make test                                  # go test -race -count=1 ./...
make build                                 # Build ./bridgemcp
make build-all                             # Build 6 binary
```

Lihat [CONTRIBUTING.md](./CONTRIBUTING.md) dan [CHANGELOG.md](./CHANGELOG.md).

## Lisensi

[MIT](./LICENSE)
