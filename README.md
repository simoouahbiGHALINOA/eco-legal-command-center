# ECO Legal Command Center

A Go service for matter intake and day-to-day legal operations. It validates intake records, tracks filing deadlines, applies transparent deadline/complexity risk triage, and summarizes open workload.

> Operational tracking only; risk labels are workflow cues, not legal advice or a substitute for counsel review.

## Run

```powershell
go run ./cmd/server
```

The server listens on `:8080` (override with `HTTP_ADDR`). `GET /health` checks readiness. The in-memory service exposes:

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/matters` | Intake a matter (JSON `id`, `client`, `type`, `jurisdiction`, `assignee`, `due_at`, `complexity` 1–5) |
| `GET` | `/api/v1/matters` | List matters ordered by deadline |
| `POST` | `/api/v1/matters/{id}/close` | Close a matter |
| `GET` | `/api/v1/dashboard` | Open/overdue/due-soon totals, risk counts, and assignee workload |

Example:

```powershell
Invoke-RestMethod -Method Post http://localhost:8080/api/v1/matters `
  -ContentType 'application/json' `
  -Body '{"id":"MAT-100","client":"Northwind Ltd.","type":"Commercial dispute","jurisdiction":"CA","assignee":"A. Lawyer","due_at":"2027-01-15T17:00:00Z","complexity":3}'
```

Run the standalone sample with `go run ./cmd/demo`. Data is held in memory and is lost at restart; deploy behind authenticated storage before using with actual client information.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project documentation

- [Architecture](docs/architecture.md)
- [Legal operations overview](docs/index.html)
