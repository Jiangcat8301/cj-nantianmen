# Nantianmen (南天门)

> **One Key to Summon All Models, Protocols Bent to Will**

[![Status](https://img.shields.io/badge/status-v0.6.0--alpha-blueviolet)]()
[![License](https://img.shields.io/badge/license-MIT-green)](./LICENSE)
[![Backend](https://img.shields.io/badge/backend-Go%201.26%20%2B%20chi%2Fv5-00ADD8)]()
[![DB](https://img.shields.io/badge/db-SQLite3%20%2B%20modernc.org%2Fsqlite-003B57)]()
[![Desktop](https://img.shields.io/badge/desktop-Electron%2045-47848F)]()
[![CLI](https://img.shields.io/badge/CLI-Go%20binary-00ADD8)]()
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)]()

With so many providers and models in use, constantly tweaking config files across agents and applications—even with external helpers—to change models for different scenarios is not only **inelegant** but also a **huge hassle**. That's why I created this little tool: to provide a **quick, easy, auditable, all‑in‑one** solution for switching providers and models.

In Chinese mythology, **Nantianmen** (南天门) is the sole gateway between Heaven and the mortal realm--all immortals must pass through this gate when descending to the world of mortals.
Nantianmen does not judge right or wrong; it does one thing: **verify the identity of those who come, let the worthy pass, and bar the unworthy.**

**This system takes its name from that metaphor.** Every AI Agent arrives at the gate carrying a token issued by Nantianmen (an `skm-` Key),
declaring which "immortal" (Provider + Model) it wishes to consult. Nantianmen verifies the token, translates the visitor's "language" (protocol conversion),
forwards the request to the corresponding celestial court, and translates the response back. All the while, it records who sought whom and how much was said.

> One sentence: **a local gateway that lets every Agent access any LLM using any protocol — translation and accounting, all in one box.**

> 🚀 **[v0.6.0](https://github.com/Jiangcat8301/cj-nantianmen/releases/tag/v0.6.0) released** — 2026-12-19. See [CHANGELOG](./CHANGELOG.md).
>
> | Asset | Platform | Arch | Size | SHA-256 | Download |
> | --- | --- | --- | --- | --- | --- |
> | Desktop | Windows | x64 | 114.1 MB | `7ec35633083c84fd35f53290e7150cc22078cd5eceed52efd6ac8b5175af10c5` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-0.6.0-win-x64.exe) |
> | Server (standalone) | Windows | x64 | 11.8 MB | `ad70b75bd8fea5536dfa36ab39775e6d9169b8e7f8cfbbf9fc111b06e98a344b` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-server-v0.6.0-win-x64.exe) |
> | CLI | Windows | x64 | 9.4 MB | `03da891ec160a9f78893ef2325c802b9815ca0e3ae896995ff4ee7fc6a86f08d` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-cli-v0.6.0-win-x64.exe) |
> | Desktop | macOS | arm64 | 117.0 MB | `3d210e01e0e3b1690e2a58f6d49f4a61166b5b3c95bb33928074647f0a3f04ce` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-0.5.5-mac-arm64.dmg) |
> | Server (standalone) | macOS | arm64 | 16.0 MB | `de24cf6c645f92cdad777750e0aa74f5ea0e00788e612b4a352051addea945e0` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-server-v0.5.5-mac-arm64) |
> | CLI | macOS | arm64 | 8.5 MB | `b0b76dc46aac838e914f79b3c83968bb1df05a648a7c1b5379e90c51e932362e` | [Download](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-cli-v0.5.5-mac-arm64) |
>
> ℹ️ v0.6.0 macOS assets are not built yet (GitHub Actions builds them on the tag) — macOS still points at v0.5.5; the three Windows assets are the v0.6.0 local builds (SHA-256 matches the files in `releases/`).

---

## ☰ Overview · What is Nantianmen

> In Taoist cosmology, the Southern Heavenly Gate is the sole official passage through which the celestial gods, spirits, and beings of the three realms appear before the Heavenly Court. It is guarded in rotating shifts by the Four Heavenly Kings and celestial soldiers, who verify immortal registers, screen visitors, and bar evil intrusions — the only external entry to the celestial realm, recorded in the *Wushu Miyi* and the traditional celestial bureaucracy.

**Nantianmen (南天门)** is a **local multi-protocol LLM proxy gateway**.
Any Agent (Hermes / OpenClaw / Codex / scripts) can connect via OpenAI or Anthropic protocol,
and Nantianmen forwards the request to a registered LLM Provider (OpenAI / Anthropic / Volcengine ARK / any compatible service).

When the Agent's protocol differs from the Provider's, Nantianmen automatically performs **protocol conversion** (request body + real-time SSE conversion).
Responses are streamed through (SSE pipe-through) without buffering or truncation.

Two management interfaces:

- **Admin API** (`/api/admin/*`) - Provider / API Key / Stats / settings / database switch, consumed by Desktop and CLI
- **LLM Proxy API** (`/v1/*`) - Agent request entry, compatible with OpenAI Chat Completions and Anthropic Messages

**First-time startup**: server auto-creates `nantianmen-conf.json` (sqlite3 + localhost + admin password defaults to `admin`). Change password via `POST /api/admin/password/change`.

**Shared data directory**: all three launchers write to the same home-directory subdir `~/.cj-nantianmen/` (cli/desktop/server share one `nantianmen-conf.json` + `nantianmen.db`):

| OS | Path |
|---|---|
| Windows | `C:\Users\<you>\.cj-nantianmen\` |
| macOS | `/Users/<you>/.cj-nantianmen/` |
| Linux | `/home/<you>/.cj-nantianmen/` |

conf + db files live here. `-c/-D` flags override for custom paths.

## Architecture (v0.4.23)

```
cj-nantianmen/
├── server/         # Go server (pure Go, chi/v5 + modernc.org/sqlite)
│   ├── cmd/nantianmen-server/  # entrypoint
│   └── internal/               # api / commlog / conf / db / llm / modelmap / stats
├── cli/            # Go CLI (stdlib, single file)
│   └── main.go
├── desktop/        # Electron + Vue3 + Vite + Tailwind desktop UI
│   └── electron/main.cjs # spawn nantianmen-server
└── releases/       # Build artifacts (not in repo)
nantianmen-conf.json          # host/port/password/salt/log_enabled/database/window_state
nantianmen.db                 # SQLite file (default; includes communication_log table)
communication_log.json        # Legacy comm log (pre-v0.2.7); auto-migrated to nantianmen.db on first run, then deleted
~/.cj-nantianmen/config.json  # CLI client-side state
```

### Three Components

| Component | Language | Startup |
|-----------|----------|---------|
| **server** | Go 1.26 + chi/v5 + modernc.org/sqlite | `cd server && go build -o ../releases/nantianmen-server.exe ./cmd/nantianmen-server/` |
| **desktop** | Electron 45 + Vue3 + Vite | `cd desktop && npm install && npm run electron:dev` |
| **cli** | Go (stdlib) | `cd cli && go build -o ../releases/nantianmen-cli.exe .` |

### Communication Flow

```
Agent ──(skm-xxx, Authorization: Bearer *** Server
                                                     │
                                       ┌─────────────┴─────────────┐
                                       │ O(1) in-memory model map   │
                                       │ md5(M+salt) admin auth     │
                                       │ OpenAI ⇄ Anthropic convert │
                                       │ SSE streaming conversion   │
                                       │ Model auth check (v0.2.14) │
                                       └─────────────┬─────────────┘
                                                     ▼
                                             LLM Provider
```

Admin client:

```
CLI / Desktop ──(Bearer M=md5(pwd))──► /api/admin/*
```

## Public-Internet Tunneling (v0.5.0+)

Nantianmen only listens on `127.0.0.1:38271` by default. To expose it to the public internet, the Desktop and CLI integrate [FRPC](https://github.com/fatedier/frp) as an independent child process:

- **Desktop**: open the "Reverse Proxy" sidebar page → first visit, click "Download latest FRPC" (auto-pulls the platform-appropriate binary from GitHub releases and extracts it into `userData/frpc/`) → fill in the FRPS address / port / token / remote port / local port → "Start FRPC".
- **CLI**: `nantianmen reverse-proxy download`, `nantianmen reverse-proxy config key=value ...`, `nantianmen reverse-proxy start | stop | status`.

When `auto_start` is enabled, Desktop boots also spawn frpc; on Desktop exit `taskkill /T /F` kills the whole tree. FRPC is fully independent — its crash does not affect local `127.0.0.1:38271` access.

⚠️ Some antivirus products (Defender SmartScreen, 360, AVG, …) flag `frpc.exe` as a potential threat and quarantine it automatically — a known issue with frp, see [issue #3637](https://github.com/fatedier/frp/issues/3637). If the binary disappears after download, whitelist `%APPDATA%\cj-nantianmen\frpc\frpc.exe` and click "Download latest FRPC" again. For production deployments we recommend FRPS `tls.force = true` plus an `allowPorts` allowlist.

## Embedding Dimension Truncation

Upstream embedding models (LM Studio / llama.cpp) **honor no downscaling parameter** — `dimensions` only works for OpenAI's official `text-embedding-3` family, and `embedding_dimensions` / `truncate_dim` are equally ignored. The reduction has to happen gateway-side: **take the first N dimensions and re-normalize L2** (the upstream returns a normalized vector, so a slice has norm < 1; without renormalizing, downstream cosine similarity drifts).

Each embedding model carries its own truncation target:

| Surface | Usage |
|---|---|
| Admin API | `PUT /api/admin/providers/{id}/models/{modelId}` with `embedding_dim` (`0` = no truncation, or `1..2048`; out of range → 400) |
| CLI | `nantianmen models setdim <provider-id> <model-id> <dim>`; `nantianmen models ls` appends a `dim=768` / `dim=native` column for embedding models |
| Desktop | "Model Management → Edit Model Settings" shows an "Embedding Dim" input for embedding models (default 768, max 2048, 0 = no truncation); the model list gains a dimension tag after the model name |

`0` = no truncation (use the upstream native dimension). The 2048 ceiling comes from pgvector's 2000-dimension HNSW index limit — anything higher cannot be indexed downstream.

⚠️ **Switching the embedding model ≠ switching the dimension.** Stored vectors live in the old model's space; new queries use the new model's space, and the two are not comparable → semantic retrieval **degrades silently** (no error, just garbage hits). Changing the model requires re-embedding the downstream vector store in full.

## API Reference

Full endpoint list: see [docs/api-en.md](./docs/api-en.md).

## CLI Reference

Full command list: see [docs/cli-en.md](./docs/cli-en.md).

## Quick Start

### Server

```bash
cd server
go build -o ../releases/nantianmen-server.exe ./cmd/nantianmen-server/
# Listens on http://127.0.0.1:38271, all routes active
```

### CLI

```bash
cd cli
go build -o ../releases/nantianmen-cli.exe .
nantianmen-cli.exe setup           # writes host/port/db/admin password
nantianmen-cli.exe health          # check server status
nantianmen-cli.exe provider ls     # list providers
```

### Desktop

```bash
cd desktop
npm install
npm run electron:dev          # dev: spawns server binary
npm run electron:build        # outputs ../releases/nantianmen-<version>-win-x64.exe
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.26 + chi/v5 + modernc.org/sqlite (pure Go) |
| Frontend | Electron / Vue 3 / Vite / Tailwind CSS |
| CLI | Go (stdlib) |
| Database | SQLite3 (modernc.org/sqlite, pure-Go implementation) |
| Config | Single JSON file, memory-resident |

## Security

- Admin API uses `Bearer M` where `M = md5(RAWPASSWORD)`; raw password never reaches server.
- Admin password is stored as `md5(md5(RAWPASSWORD) + salt)`. Salt is a 6-char `[A-Za-z0-9]` random string generated on first setup. Password change regenerates the salt, immediately invalidating the old md5.
- Server listens on `0.0.0.0`; all `/api/admin/*` and `/v1/chat/*` require a Token (no Token → 401). `/v1/health` is public.
- Provider API keys are server-side only; admin API list responses mask them as `1234...efgh`.
- **v0.2.14 new**: API key model authorization — calling unauthorized models returns `403 model not authorized`.

## Provider Naming Constraints

- Provider name must not contain **spaces**
- Provider name must not contain **underscores `_`**
- Model name may contain underscores. Model ID format `{provider}_{model}`.
- Endpoint layout: OpenAI base_url ends with `/v1`; Anthropic base_url does not.

## Tests

```bash
# Go server: build + vet
cd server && go build ./... && go vet ./...
```

## Compatibility

- Windows / Linux / macOS
- Go 1.26+ (server + CLI)
- Electron 45+ (Desktop)

## License

MIT
