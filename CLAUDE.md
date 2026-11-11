# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project context

An ML experiment tracker (projects → experiments → runs, with models, datasets, hyperparameters, metrics) built for Purdue CS 348. The course grades **database work**: relational schema design, raw SQL, joins/aggregation for reports, indexes, and transactions. Keep the frontend minimal; put effort into the schema, SQL, and backend. The two required features are a CRUD interface for one main entity (likely runs) and a filterable report page backed by aggregate SQL queries. See README.md for the planned data model, the planned REST routes (`/api/runs`, `/api/reports/runs`), and the development roadmap.

The project is early: the backend has only `GET /api/hello`, and there is no database code, schema, or migrations yet.

## Commands

Backend (Go, from `backend/`):
- `go run main.go` starts the server on `:8080`
- `go build ./...` / `go vet ./...`
- `go test ./...` (no tests exist yet); a single test: `go test -run TestName ./...`

Frontend (React + Vite, from `frontend/`):
- `npm install`, then `npm run dev` (serves on `:5173`)
- `npm run build`, `npm run lint` (ESLint flat config in `eslint.config.js`)
- No frontend test runner is configured.

## Architecture

- **backend/**: a single `package main` using the standard library's `net/http` `ServeMux`. All routes are wrapped with `github.com/rs/cors` `cors.Default()` so the Vite dev server on a different port can call it. Add new handlers to the mux in `main()`. Planned DB access is `database/sql` with a PostgreSQL driver and raw, parameterized SQL (`$1, $2, ...`), not an ORM.
- **frontend/**: plain JavaScript (JSX, not TypeScript), React 19, Vite. There is no Vite dev proxy, so the frontend calls the backend at `http://localhost:8080` directly, which depends on the CORS middleware. `src/App.jsx` is currently a static page; the README says it shows backend connection status, but it does not fetch `/api/hello` right now.
- **Database**: PostgreSQL (installed locally, not yet wired up). No connection config or env vars are defined yet.

## Notes

- `backend/go.mod` lists `rs/cors` as `// indirect` even though `main.go` imports it directly; `go mod tidy` fixes that.
