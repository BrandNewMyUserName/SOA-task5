# Authentication service

> **Note:** This project is a university task for the subject *Service-oriented architecture of software systems*.

A small HTTP authentication service (Laboratory work №5): login with JWT access tokens, token verification, request logging, SQLite-backed users, registration, and refresh tokens.

## Requirements

- [Go](https://go.dev/dl/) (version as in `go.mod`, currently 1.25+)

## Quick start

From the repository root:

```bash
go mod tidy
go run ./cmd/api
```

The server listens on **port 8081** by default (`http://localhost:8081`).

## Environment variables

| Variable      | Description |
|---------------|-------------|
| `JWT_SECRET`  | HMAC secret for signing JWTs. If unset, a development default is used (not for production). |
| `SQLITE_DSN`  | SQLite connection string. Default: `file:auth.db?_pragma=busy_timeout(5000)` (database file `auth.db` in the working directory). |
| `PORT`        | HTTP listen port (e.g. `3000` → listens on `:3000`). If unset, **8081** is used. |

## First-time database / demo user

On first run, if the database has no users, a demo account is created:

- **Email:** `student@example.com`
- **Password:** `secret123`

To start from scratch, stop the server and delete `auth.db`, then run again.

## API

| Method | Path        | Description |
|--------|-------------|-------------|
| `POST` | `/login`    | JSON `{"email":"...","password":"..."}` → access JWT + refresh token. |
| `GET`  | `/verify`   | Header `Authorization: Bearer <access_token>` → JSON with `authorized` and `email`. |
| `POST` | `/register` | JSON `{"email":"...","password":"..."}` → creates user (password stored hashed). |
| `POST` | `/refresh`  | JSON `{"refresh_token":"..."}` → new access JWT (same refresh token remains valid until expiry). |

### Examples (curl)

Login:

```bash
curl -s -X POST http://localhost:8081/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"student@example.com\",\"password\":\"secret123\"}"
```

Verify (replace `TOKEN` with the `token` value from login):

```bash
curl -s http://localhost:8081/verify \
  -H "Authorization: Bearer TOKEN"
```

Register:

```bash
curl -s -X POST http://localhost:8081/register \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"user@example.com\",\"password\":\"yourpassword\"}"
```

Refresh access token:

```bash
curl -s -X POST http://localhost:8081/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"REFRESH_FROM_LOGIN\"}"
```

## Build binary

```bash
go build -o auth-service ./cmd/api
```

Run `./auth-service` (or `auth-service.exe` on Windows) from the directory where you want `auth.db` to be created (unless you override `SQLITE_DSN`).

## Docker

```bash
docker build -t auth-service .
docker run --rm -p 8081:8081 auth-service
```

## Project layout

- `cmd/api/` — entrypoint, HTTP handlers, routes, JWT helpers, SQLite access, JSON helpers.

All incoming requests are logged (method, path, client address).
