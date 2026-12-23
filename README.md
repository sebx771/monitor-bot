# Monitor Bot

> Cloud service monitoring and control bot written in Go.

Practice bot that automates administration tasks through programmable workers (periodic execution with cooldown on failures). Currently manages **Aiven** services in production, with a clean architecture (ports and adapters) ready for new integrations.

---

## 📋 Index

- [Current status](#current-status)
- [Project flow](#project-flow)
- [Features](#features)
- [Technologies](#technologies)
- [Architecture](#architecture)
- [API Endpoints](#api-endpoints)
- [Requirements](#requirements)
- [Configuration](#configuration)
- [Usage](#usage)
- [Roadmap](#roadmap)
- [Changelog](#changelog)

---

## 🚦 Current status

| Module | Status | Detail |
|---|---|---|
| **Aiven** | 🟢 Active | Production worker: checks and starts powered-off services |
| **Supabase** | 🟢 Active | Worker that monitors Supabase projects and restores inactive ones |
| **HTTP API** | 🟢 Active | REST endpoints for status monitoring and manual triggers |
| **UI Dashboard** | 🟢 Active | Web dashboard with worker status, admin login, and manual triggers |
| **Logger** | 🟢 Active | Centralized structured logging system |
| **Aternos** | 🔴 Disabled | Removed from `main` due to headless and Cloudflare issues |

> [!WARNING]
> The **Aternos** module is disabled due to **Cloudflare** blocks in headless mode. Its code is retained under `internal/integrations/aternos` pending review: it will be replaced with another strategy or deleted in the future.

---

## 🔄 Project flow

```mermaid
flowchart TD
    A[main.go] --> B[Load .env configuration]
    B --> C[Aiven worker]
    C --> D{Run task}
    D --> E[Per credential<br/>TOKEN_n / PROJECT_n]
    E --> F[GET project services]
    F --> G{Service POWEROFF?}
    G -- Yes --> H[POST start service]
    G -- No --> I[Next project]
    H --> I
    I --> J{Errors?}
    J -- Yes --> K[30 min cooldown]
    J -- No --> L[Wait 60 min interval]
    K --> L
    L --> D
```

---

## ✨ Features

| Feature | Module | Description |
|---|---|---|
| Programmable worker | `internal/worker` | Periodic execution with interval, cooldown on failures and protection against overlapping cycles |
| Aiven checker | `internal/integrations/aiven` | Checks service status per project and automatically starts those that are `POWEROFF` |
| Supabase checker | `internal/integrations/supabase` | Lists Supabase projects and restores those that are `INACTIVE` |
| Multi-project | `internal/integrations/aiven` | Supports multiple Aiven projects in parallel; an API failure does not abort the others (`errors.Join`) |
| Centralized logger | `internal/logger` | Structured logs with attributes and per-module context |
| Signal handling | `cmd/main.go` | Clean shutdown with `SIGINT`/`SIGTERM` (Ctrl+C) |
| Dynamic worker activation | `internal/config` | Enables each worker via environment variables (`*_ENABLED`) |
| In-memory status store | `internal/status` | Thread-safe store for worker status and resource state |
| REST API | `internal/api` | Endpoints to inspect status and trigger runs on demand |
| Manual trigger | `internal/worker` | Execute task cycles immediately outside interval via POST trigger |

### ⏸️ Paused features (Aternos module)

| Feature | Module | Pause reason |
|---|---|---|
| Minecraft server ping | `internal/integrations/aternos/minecraft` | Cloudflare blocks in headless mode |
| Playwright + Chromium automation | `internal/integrations/aternos/adapters` / `internal/integrations/aternos/automation` | Removed from the main flow, pending redesign or removal |
| GitHub Gist session sync | `internal/integrations/aternos/adapters` | Depended on the Aternos browser flow |

---

## 🛠️ Technologies

| Technology | Use |
|---|---|
| [Go 1.26](https://go.dev/) | Main language |
| [Gin](https://gin-gonic.com/) | HTTP REST API & CORS |
| [React 19](https://react.dev/) + [TypeScript](https://www.typescriptlang.org/) | UI Dashboard |
| [Vite](https://vite.dev/) | Frontend build tool |
| Aiven REST API | Cloud service management |
| Supabase REST API | Supabase project management |
| Docker | Multi-stage build for deploy |
| [playwright-go](https://github.com/mxschmitt/playwright-go) | Browser automation *(paused)* |
| Chromium | Controlled browser *(paused)* |
| [go-mcping](https://github.com/iverly/go-mcping) | Minecraft server ping *(paused)* |

---

## 🏗️ Architecture

Project organized under **clean architecture** principles (ports and adapters):

```
cmd/
└── main.go                 # App entrypoint: starts workers & HTTP server
internal/
├── api/                    # HTTP layer (Gin handlers & router)
├── config/                 # Module configurations from .env
├── integrations/
│   ├── aiven/              # Client & checker for Aiven API
│   ├── supabase/           # Client & checker for Supabase API
│   └── aternos/            # Paused integration (Minecraft / Playwright)
├── logger/                 # Structured logging system (slog)
├── status/                 # Thread-safe in-memory status store & registry
└── worker/                 # Periodic task engine & trigger channel
storage/                    # Browser session persistence (state.json)
ui/                         # Frontend dashboard (React + TypeScript + Vite)
```

> Modules marked as *paused* in [Current status](#-current-status) are not executed from `main`. Provider-specific code stays inside its integration; shared configuration, logging, and worker infrastructure remain outside `internal/integrations`.

---

## 🔌 API Endpoints

Base URL: `http://localhost:8080`

| Method | Endpoint | Receives | Response | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/` | — | `200` `{"status":"ok"}` | API healthcheck |
| `GET` | `/api/v1/status` | — | `200` `WorkerStatus[]` | Returns the current status of enabled workers and `paused` entries for disabled workers |
| `POST` | `/api/v1/auth/login` | JSON `username`, `password` | `200` sets an HttpOnly session cookie; `401` on invalid credentials | Starts an admin session |
| `GET` | `/api/v1/auth/me` | — | `200` `{"authenticated":boolean,...}` | Checks the current admin session |
| `POST` | `/api/v1/auth/logout` | Admin session cookie | `200` | Ends the current admin session |
| `POST` | `/api/v1/workers/:id/trigger` | Admin session cookie; URL param `:id` (`aiven`, `supabase`) | `202` queued; `401` unauthenticated; `404` worker unavailable; `409` busy or trigger pending | Executes a worker cycle immediately |
> [!TIP]
> For a comprehensive guide with examples in cURL, TypeScript, React and Python, see the [API Consumption Guide (API.md)](API.md).

---

## 📦 Requirements

| Requirement | Version | Notes |
|---|---|---|
| Go | 1.26+ | Required; see `go.mod` |
| Docker | — | Optional, for deploy |
| Node.js + Chromium | — | Only if the Aternos module is reactivated (`npx playwright install chromium`) |

---

## ⚙️ Configuration

Copy `.env.example` to `.env` and fill in the values.

The admin dashboard login requires `ADMIN_USERNAME` and `ADMIN_PASSWORD_HASH` (a bcrypt hash of the admin password). The session cookie is HttpOnly and valid for eight hours. Worker status and the API healthcheck are public; logging in is required only for manual worker triggers.

### Worker activation

Each worker can be independently enabled through a boolean environment variable.

| Variable | Description |
|---|---|
| `AIVEN_ENABLED` | Enables the Aiven worker (`true`/`false`) |
| `ATERNOS_ENABLED` | Enables the Aternos worker (`true`/`false`) |
| `SUPABASE_ENABLED` | Enables the Supabase worker (`true`/`false`) |

### Active variables (Aiven)

| Variable | Required | Description |
|---|:-:|---|
| `AIVEN_TOKEN_1` | ✅ | API token; Aiven projects accessible to the token are discovered automatically |
| `AIVEN_TOKEN_2`, etc. | ❌ | Additional Aiven API tokens |
| `AIVEN_TOKEN` | ❌ | Legacy single-token variable used when no indexed tokens are set |

```env
AIVEN_TOKEN_1= token_api_aiven_1
AIVEN_TOKEN_2= token_api_aiven_2
```

### Active variables (Supabase)

| Variable | Required | Description |
|---|:-:|---|
| `SUPABASE_TOKEN_1` | ✅ | Supabase API token |
| `SUPABASE_TOKEN_2`, etc. | ❌ | Additional Supabase API tokens |
| `SUPABASE_TOKEN` | ❌ | Legacy single-token variable used when no indexed tokens are set |

### Paused variables (Aternos module)

| Variable | Description |
|---|---|
| `HOST` | Minecraft server address |
| `PORT` | Server port |
| `SERVER_ID` | Server ID in Aternos |
| `STORAGE_PATH` | Session file path (`storage/state.json`) |
| `HEADLESS` | Browser headless mode |
| `GITHUB_TOKEN` / `GIST_ID` | Session sync via Gist |

---

## 🚀 Usage

```sh
go run ./cmd
```

Or with Docker:

```sh
docker build -t monitor-bot .
docker run --env-file .env monitor-bot
```

The bot starts the enabled workers (Aiven, Supabase or Aternos), which:

1. Run the check immediately on startup.
2. Review the configured projects every **60 minutes**.
3. Automatically start services that are powered off (`POWEROFF`) / restore inactive projects.
4. If an API call fails, it waits a **30 minute cooldown** before retrying.
5. Stops cleanly with `Ctrl+C` (`SIGINT`/`SIGTERM`).

---

## 🗺️ Roadmap

- [ ] Redesign or remove the Aternos module
- [ ] Support for other hosting platforms

---

## 📄 Changelog

Version history available in [CHANGELOG.md](CHANGELOG.md).
