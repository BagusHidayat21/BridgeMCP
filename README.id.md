<div align="center">

# BridgeMCP

Konektor Web-to-Local self-hosted untuk **Model Context Protocol (MCP)** melalui Streamable HTTP, dikemas dalam satu binary Go dengan system tray native dan konsol React tertanam.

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

BridgeMCP membuka folder ruang kerja lokal ke klien MCP lewat `POST /mcp` tanpa mengunggah proyek ke layanan cloud. Pada branch `main`, seluruh backend, sandbox keamanan, system tray native, notifikasi/dialog OS, dan konsol React tertanam dikompilasi menjadi satu binary ringan (~8–11 MB).

> Mencari versi Node.js / TypeScript sebelumnya? Gunakan branch [`ts`](../../tree/ts).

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
      <p align="center"><strong>Kotak persetujuan.</strong> Menampilkan lokasi berkas, diff, atau perintah lengkap dengan batas waktu sebelum dijalankan.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/connect-auth.png" alt="Layar koneksi dan autentikasi" />
      <p align="center"><strong>Koneksi &amp; Autentikasi.</strong> Kontrol tunnel cepat, token tersamar, cuplikan klien, daftar host/CORS, dan templat OAuth 2.1.</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/vault.png" alt="Ruang pemulihan" />
      <p align="center"><strong>Ruang Pemulihan.</strong> Cadangan sebelum edit di <code>.mcp-backups/</code> dan item terhapus di <code>.mcp-trash/</code>.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/activity.png" alt="Log aktivitas" />
      <p align="center"><strong>Aktivitas.</strong> Aliran SSE langsung berisi panggilan MCP, permintaan yang ditolak (401/403), dan latensi.</p>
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
    TUNNEL -->|Hanya /mcp| GUARD["Penjaga HTTP & Auth<br/>(Host, Origin, SHA-256 / JWKS)"]
    GUARD --> MCP["Server MCP Stateless<br/>(Streamable HTTP POST)"]
    MCP --> SANDBOX["Sandbox Path & Exec<br/>(realpath, tanpa shell, redaksi)"]
    SANDBOX --> HITL["Antrean Persetujuan & Hanya Baca"]
    HITL --> WS["Folder Ruang Kerja<br/>(.mcp-backups, .mcp-trash)"]

    USER["Browser Lokal / System Tray"] -->|Hanya 127.0.0.1 / Native| UI["Konsol Tertanam & Tray<br/>(SSE, tidak lewat proxy)"]
    UI <-->|Event & keputusan| HITL
```

Konsol tertanam (`/`) dan `/api/dashboard/*` hanya menerima koneksi langsung dari `127.0.0.1` atau `::1` tanpa header forwarding (`CF-Connecting-IP`, `X-Forwarded-For`, `Forwarded`, `X-Real-IP`). Setiap perubahan juga wajib menyertakan `X-BridgeMCP-Console: 1` dan `Origin` loopback yang cocok. Saat tunnel aktif, hanya `/mcp` yang dapat diakses dari luar.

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

> Di desktop Linux, klik ganda akan menjalankan aplikasi di **System Tray** (ikon oranye di top bar kanan). Pasang shortcut App Menu dengan `bash scripts/install-desktop.sh`.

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

Membutuhkan **Go >= 1.24** (serta **Node.js 24 / pnpm 10** hanya bila ingin build ulang `web/dist`).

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
| Claude.ai (Custom Connectors) | Remote MCP + HTTPS | Didukung | Gunakan Named Tunnel HTTPS dan OAuth 2.1 lewat IdP eksternal. |
| ChatGPT (Remote MCP) | Remote MCP + HTTPS | Didukung | Butuh HTTPS stabil (Named Tunnel) dan OAuth 2.1. |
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
| `list_files` | Baca | Menampilkan isi folder di dalam root yang diizinkan (melewati `node_modules` dan `.git`). |
| `read_file` | Baca | Membaca potongan baris lengkap dengan nomor baris dan hash SHA-256. |
| `edit_file` | Tulis | Mengganti potongan teks unik dengan cadangan `.mcp-backups/` dan kunci SHA-256 opsional. |
| `write_file` | Tulis | Membuat atau menimpa berkas secara atomik dengan cadangan `.mcp-backups/` dan kunci SHA-256 opsional. |
| `delete_to_trash` | Tulis | Memindahkan berkas/folder ke `.mcp-trash/` alih-alih menghapus permanen. |
| `search_code` | Baca | Mencari teks/regex via `rg` dengan cadangan pure-Go. |
| `run_command` | Eksekusi | Menjalankan binary dari daftar izin (`git`, `rg`, `fd`, `fdfind`, `pnpm`, `tsc`, `node`) tanpa shell. |

---

## Model Keamanan dan Batasannya

Yang sudah diterapkan:

- **Isolasi konsol.** Cek socket loopback, tolak header proxy, wajib `X-BridgeMCP-Console: 1`, dan cocokkan `Origin` loopback pada mutasi.
- **Autentikasi.** Perbandingan digest SHA-256 constant-time (`crypto/subtle.ConstantTimeCompare`) untuk token Bearer statis. Mode OAuth 2.1 memvalidasi JWT asimetris (`RS*`, `PS*`, `ES*`, `EdDSA`) via JWKS dengan crypto stdlib Go dan menyediakan metadata RFC 9728 di `/.well-known/oauth-protected-resource`. `HS*` dan `alg: none` ditolak.
- **Validasi Host dan CORS.** Daftar izin `Host` ketat (anti-DNS rebinding) dan `Origin` exact-match pada `/mcp` (tanpa wildcard `*`).
- **Sandbox path.** Resolusi symlink dengan `filepath.EvalSymlinks` (naik ke ancestor terdekat untuk berkas baru) dan cek batas via `filepath.Rel`. Memblokir `.env*`, `.ssh/`, `.git/config`, `id_rsa`/`id_ed25519`, `*.pem`, `*.key`, `.npmrc`, dan `.aws/credentials`.
- **Eksekusi perintah.** `exec.CommandContext` langsung (tanpa shell), daftar izin binary, penjaga flag (`git -c`, `node -e/-p/-r`), environment terfilter, maks 3 proses bersamaan, timeout, batas output 256 KB per stream, serta redaksi token, JWT, dan URI database.
- **Pemulihan dan persetujuan.** Mode Hanya Baca, sakelar per alat, popup persetujuan realtime di konsol (dengan fallback dialog OS native bila tidak ada tab konsol terbuka), cadangan otomatis dengan metadata sidecar, dan folder sampah.

Detail lengkap dan cara pelaporan celah keamanan ada di [SECURITY.md](./SECURITY.md).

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
- Versi Node.js 24 legacy (branch `ts`): **~117 MB RSS**

---

## Pengembangan

```bash
make build-ui   # Bangun UI konsol ke web/dist/
make vet        # Jalankan go vet ./...
make test       # Jalankan go test -race -count=1 ./...
make build      # Build ./bridgemcp untuk OS/arch saat ini
make build-all  # Build 6 binary OS/arch ke dist/go/
```

## Lisensi

[MIT](./LICENSE)
