# API Consumption Guide — Monitor Bot

> Detailed technical documentation for integrating and consuming the **Monitor Bot** REST API.

---

## 📌 Table of Contents

1. [General Information](#-general-information)
2. [CORS Policies & Security](#-cors-policies--security)
3. [HTTP Status Codes](#-http-status-codes)
4. [Data Models & Schemas](#-data-models--schemas)
5. [API Endpoints](#-api-endpoints)
   - [Healthcheck](#1-healthcheck)
   - [Get General Status](#2-get-general-status)
   - [Authentication](#3-authentication)
   - [Manually Trigger a Worker](#4-manually-trigger-a-worker)
6. [Consumption Examples](#-consumption-examples)
   - [cURL](#curl)
   - [TypeScript / JavaScript (Fetch API)](#typescript--javascript-fetch-api)
   - [React Hook (Frontend Dashboard)](#react-hook-frontend-dashboard)
   - [Python (requests)](#python-requests)
7. [Best Practices & Error Handling](#-best-practices--error-handling)

---

## 🌐 General Information

- **Default Base URL:** `http://localhost:8080`
- **Version Prefix:** `/api/v1`
- **Exchange Format:** `application/json`
- **Server Mode:** Configurable via the `GIN_MODE` environment variable (`release` by default, or `debug`).
- **Authentication:** Healthcheck, worker status, login, and session-check endpoints are public. Logging out and manually triggering workers require the admin session cookie created by login.
- **Admin credentials:** Configure `ADMIN_USERNAME` and `ADMIN_PASSWORD_HASH` (bcrypt) on the server. Sessions are held in memory and expire after eight hours.

---

## 🛡️ CORS Policies & Security

The router ([internal/api/router.go](internal/api/router.go)) currently allows the deployed dashboard origin:

| Parameter | Configuration |
|---|---|
| **Allowed Origins (`AllowOrigins`)** | `https://monitor-bot-delta.vercel.app` |
| **Allowed Methods (`AllowMethods`)** | `GET`, `POST`, `OPTIONS` |
| **Allowed Headers (`AllowHeaders`)** | `Origin`, `Content-Type`, `Accept`, legacy `X-API-Key` (not used by current routes) |
| **Exposed Headers (`ExposeHeaders`)** | `Content-Length` |
| **Allow Credentials (`AllowCredentials`)** | `true` (required for the session cookie) |
| **Preflight Cache Duration (`MaxAge`)** | `12 hours` |

> [!NOTE]
> The current CORS configuration does not allow the local Vite origin (`http://localhost:5173`). Add an exact origin to `AllowOrigins` in `internal/api/router.go` when serving the frontend from another domain or port. Do not use a wildcard with credentialed requests.
>
> In `release` mode, the session cookie is `Secure` and requires HTTPS. For local HTTP testing, run the API with `GIN_MODE=debug`; the local Vite origin must still be added to the CORS allowlist.

---

## 🚦 HTTP Status Codes

| Code | Meaning | Context in Monitor Bot |
|---|---|---|
| `200 OK` | Successful request | Returns healthcheck status or list of active workers and their monitored services. |
| `202 Accepted` | Accepted request | Manual trigger request received and queued for execution. |
| `401 Unauthorized` | Authentication failed | Login credentials are invalid, or a protected request has no valid session cookie. |
| `404 Not Found` | Resource not found | The specified worker does not exist or is inactive. |
| `409 Conflict` | Concurrency conflict | The worker is already busy executing a cycle or already has a pending trigger. |
| `500 Internal Server Error` | Server error | Unexpected failure within the HTTP server. |

---

## 📦 Data Models & Schemas

### 1. `WorkerStatus`

Represents the current state of a worker stored in the in-memory registry ([internal/status/workers_status.go](internal/status/workers_status.go)):

| Field | Type | Required | Description |
|---|---|---|---|
| `id` | `string` | Yes | Unique worker identifier (`"aiven"`, `"supabase"`). |
| `name` | `string` | Yes | Display name (`"Aiven"`, `"Supabase"`). |
| `status` | `string` | Yes | Worker health status (`"operational"`, `"degraded"`, `"error"`, `"paused"`). |
| `last_run` | `string` (ISO 8601) | Yes | UTC timestamp of last cycle execution (e.g. `"2026-10-17T16:15:30Z"`). |
| `services` | `MonitoredService[]` | Yes | Collection of services or projects supervised by this worker. |
| `message` | `string` | No | Optional descriptive message (reason for error or degraded state). |

#### `status` Values:
- `"operational"`: All checked services/projects passed with no errors.
- `"degraded"`: Partial failure (some projects/services failed, but not all).
- `"error"`: Critical failure (all checks failed or external API error).
- `"paused"`: The worker is paused.

---

### 2. `MonitoredService`

Details for an individual resource tracked by a worker:

| Field | Type | Required | Description |
|---|---|---|---|
| `target` | `string` | Yes | Resource name or identifier (e.g. `"mysql-13396a35"`, `"my-project-ref"`). |
| `scope` | `string` | No | Scope or parent project identifier (e.g. `"terranova1244-6338"`). |
| `state` | `string` | Yes | State reported by provider (e.g. `"RUNNING"`, `"POWEROFF"`, `"ACTIVE_HEALTHY"`, `"INACTIVE"`). |
| `message` | `string` | No | Optional error or descriptive message. |

---

### 3. TypeScript Definitions (for Frontend / Node.js)

```typescript
export type WorkerHealthStatus = 'operational' | 'degraded' | 'error' | 'paused';

export interface MonitoredService {
  target: string;
  scope?: string;
  state: string;
  message?: string;
}

export interface WorkerStatus {
  id: string;
  name: string;
  status: WorkerHealthStatus;
  last_run: string;
  services: MonitoredService[];
  message?: string;
}

export interface TriggerResponse {
  message: string;
  worker: string;
}

export interface ErrorResponse {
  error: string;
}
```

---

## 🔌 API Endpoints

### 1. Healthcheck

Check whether the REST API is running and ready to handle requests.

- **Method:** `GET`
- **Route:** `/api/v1/`
- **Authentication:** None
- **Headers:**
  - `Accept: application/json`

#### Success Response (`200 OK`):
```json
{
  "status": "ok"
}
```

---

### 2. Get General Status

Fetches all registered workers along with their monitored service states.

- **Method:** `GET`
- **Route:** `/api/v1/status`
- **Authentication:** None
- **Headers:**
  - `Accept: application/json`

#### Success Response (`200 OK`):
```json
[
  {
    "id": "aiven",
    "name": "Aiven",
    "status": "operational",
    "last_run": "2026-10-17T16:00:05.123456Z",
    "services": [
      {
        "target": "pg-production",
        "scope": "my-aiven-project",
        "state": "RUNNING"
      },
      {
        "target": "redis-cache",
        "scope": "my-aiven-project",
        "state": "POWEROFF"
      }
    ],
    "message": ""
  },
  {
    "id": "supabase",
    "name": "Supabase",
    "status": "operational",
    "last_run": "2026-10-17T16:00:10.987654Z",
    "services": [
      {
        "target": "abcdefghijklmnop",
        "state": "ACTIVE_HEALTHY"
      }
    ],
    "message": ""
  }
]
```

> [!TIP]
> Disabled workers are included with a `paused` status, so the endpoint can still return entries when every worker is disabled.

---

### 3. Authentication

#### Login

- **Method:** `POST`
- **Route:** `/api/v1/auth/login`
- **Authentication:** None
- **Request body:**

```json
{
  "username": "admin",
  "password": "<admin-password>"
}
```

On success, the server returns `200 OK` and sets an HttpOnly `monitor_session` cookie. The cookie is valid for eight hours. In release mode it is marked `Secure` and uses `SameSite=None`; otherwise it uses `SameSite=Lax`. Invalid credentials return `401 Unauthorized`.

#### Check the current session

- **Method:** `GET`
- **Route:** `/api/v1/auth/me`
- **Authentication:** None; sends the session cookie automatically when present.

An active session returns `{"authenticated":true,"username":"admin"}`. Otherwise it returns `{"authenticated":false}`.

#### Logout

- **Method:** `POST`
- **Route:** `/api/v1/auth/logout`
- **Authentication:** Required; sends the session cookie automatically.

The server invalidates the session and expires the cookie.

---

### 4. Manually Trigger a Worker

Forces an immediate cycle for the specified worker without waiting for its scheduled ticker interval.

- **Method:** `POST`
- **Route:** `/api/v1/workers/:id/trigger`
- **Authentication:** Required. Login first; the browser or HTTP client must send the `monitor_session` cookie.
- **URL Parameters:**
  - `:id` (string, required): ID of the worker to trigger. Valid IDs in the current setup:
    - `aiven`
    - `supabase`
- **Headers:** `Accept: application/json` (optional). Include the session cookie returned by login.
- **Request Body:** Empty (no payload required).

#### Possible Responses:

##### 🟢 `202 Accepted` — Trigger enqueued
```json
{
  "message": "trigger sent",
  "worker": "aiven"
}
```

##### 🟡 `409 Conflict` — Worker busy
Returned if the worker is currently executing a cycle or already has a pending trigger in its internal channel.
```json
{
  "error": "worker is busy or a trigger is already pending"
}
```

##### 🔒 `401 Unauthorized` — Missing or invalid session
Returned if the request has no valid admin session cookie.
```json
{
  "error": "authentication required"
}
```

##### 🔴 `404 Not Found` — Worker not found or inactive
Returned if `:id` does not match any registered worker in the `Store` (or if its module is disabled in `.env`).
```json
{
  "error": "worker not found or not active"
}
```

---

## 💻 Consumption Examples

### cURL

#### 1. Check API Health
```bash
curl -X GET http://localhost:8080/api/v1/
```

#### 2. Get status for all workers
```bash
curl -X GET http://localhost:8080/api/v1/status \
  -H "Accept: application/json"
```

#### 3. Log in and save the session cookie
```bash
curl -c cookies.txt -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$ADMIN_USERNAME\",\"password\":\"$ADMIN_PASSWORD\"}"
```

#### 4. Manually trigger a worker with the saved session
```bash
curl -b cookies.txt -X POST http://localhost:8080/api/v1/workers/aiven/trigger \
  -H "Accept: application/json"
```

#### 5. Log out
```bash
curl -b cookies.txt -c cookies.txt -X POST http://localhost:8080/api/v1/auth/logout
```

---

### TypeScript / JavaScript (Fetch API)

Use `credentials: 'include'` so the browser stores and sends the HttpOnly session cookie. Do not send the admin password or a session token with worker status requests; do not place server credentials in a `VITE_*` variable.

```typescript
const API_BASE_URL = 'http://localhost:8080/api/v1';

export async function login(username: string, password: string): Promise<void> {
  const response = await fetch(`${API_BASE_URL}/auth/login`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ username, password }),
  });

  if (!response.ok) {
    throw new Error(`Login failed (${response.status})`);
  }
}

export async function fetchWorkerStatus(): Promise<WorkerStatus[]> {
  const response = await fetch(`${API_BASE_URL}/status`, {
    method: 'GET',
    headers: { Accept: 'application/json' },
  });

  if (!response.ok) {
    throw new Error(`Error ${response.status}: ${response.statusText}`);
  }

  return (await response.json()) as WorkerStatus[];
}

export async function triggerWorker(workerId: string): Promise<TriggerResponse> {
  const response = await fetch(`${API_BASE_URL}/workers/${encodeURIComponent(workerId)}/trigger`, {
    method: 'POST',
    credentials: 'include',
    headers: { Accept: 'application/json' },
  });

  if (!response.ok) {
    const data = await response.json() as { error?: string };
    throw new Error(data.error ?? `Trigger failed (${response.status})`);
  }

  return (await response.json()) as TriggerResponse;
}
```

---

### React Hook (Frontend Dashboard)

The dashboard's session state is managed by `ui/src/hooks/useAuth.ts`; API requests and worker triggers are implemented in `ui/src/services/authApi.ts` and `ui/src/services/workerApi.ts`. These requests use `credentials: 'include'`; the browser handles the HttpOnly cookie. The dashboard does not store or send the session ID itself.

---

### Python (requests)

Automation script in Python:

```python
import requests
import os

BASE_URL = "http://localhost:8080/api/v1"
session = requests.Session()

def check_status():
    url = f"{BASE_URL}/status"
    try:
        response = session.get(url, timeout=5)
        response.raise_for_status()
        workers = response.json()
        print(f"Registered workers: {len(workers)}")
        for w in workers:
            print(f"- [{w['status'].upper()}] {w['name']} (ID: {w['id']}) - Last run: {w['last_run']}")
            for s in w.get('services', []):
                scope_str = f" ({s['scope']})" if 'scope' in s else ""
                print(f"    * {s['target']}{scope_str}: {s['state']}")
    except requests.RequestException as e:
        print(f"Error querying API: {e}")

def login():
    response = session.post(
        f"{BASE_URL}/auth/login",
        json={
            "username": os.environ["ADMIN_USERNAME"],
            "password": os.environ["ADMIN_PASSWORD"],
        },
        timeout=5,
    )
    response.raise_for_status()

def trigger_worker(worker_id: str):
    url = f"{BASE_URL}/workers/{worker_id}/trigger"
    try:
        response = session.post(url, timeout=5)
        if response.status_code == 202:
            print(f"Worker '{worker_id}' triggered successfully: {response.json()}")
        elif response.status_code == 409:
            print(f"Notice: Worker '{worker_id}' is already busy or pending.")
        elif response.status_code == 404:
            print(f"Error: Worker '{worker_id}' does not exist or is inactive.")
        elif response.status_code == 401:
            print("Unauthorized: log in with valid admin credentials first.")
        else:
            print(f"HTTP Error {response.status_code}: {response.text}")
    except requests.RequestException as e:
        print(f"Connection error: {e}")

if __name__ == "__main__":
    check_status()
    login()
    print("\nTriggering Aiven worker...")
    trigger_worker("aiven")
```

---

## 💡 Best Practices & Error Handling

1. **Concurrency Management (`409 Conflict`):**
   - The trigger channel (`triggerCh`) has a buffer capacity of 1.
   - If a user clicks a button rapidly in the UI, catch the `409` code and display a friendly notification like *"Worker is already running"* instead of a crash or red alert.
   - Temporarily disable the trigger button for 3-5 seconds after receiving a `202` response.

2. **Polling Interval:**
   - The `/api/v1/status` endpoint reads directly from an in-memory store protected by a `sync.RWMutex`, making it extremely fast and lightweight.
   - For real-time dashboards, a polling interval between **3 and 10 seconds** is optimal.

3. **Dynamically Enabled Workers:**
   - If a worker (`AIVEN_ENABLED=false` or `SUPABASE_ENABLED=false`) is disabled in `.env`, its status is `paused` and it cannot be triggered; the `/api/v1/workers/:id/trigger` endpoint returns `404 Not Found`.
   - Always query `/api/v1/status` first to know which worker IDs are currently active before displaying trigger options in your UI.
