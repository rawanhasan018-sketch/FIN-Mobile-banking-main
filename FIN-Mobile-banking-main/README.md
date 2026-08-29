# FIN Mobile Banking

A mobile banking demo built with Go, Gorilla Mux, server-rendered HTML, and SQLite.

## Requirements

- Go 1.22.2 or newer

The application uses a pure-Go SQLite driver, so a C compiler is not required.

## Run locally

```powershell
go mod download
go run ./cmd
```

Open <http://localhost:8080> in a browser.

If port 8080 is already in use:

```powershell
$env:PORT = "8081"
go run ./cmd
```

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | HTTP server port |
| `DB_PATH` | `./bkash.db` | SQLite database path |

The database and required tables are created automatically on startup.

## Verification

```powershell
go test ./...
go build ./cmd
```

## Note

This project is a demonstration application. Review authentication, password hashing, session-key management, CSRF protection, transport security, and financial controls before any production use.
