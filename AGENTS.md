# Adventurer's Inn — Agent Guide

This file provides repository-wide setup and contribution guidance. Before changing files under a subdirectory, read any closer `AGENTS.md`; app-specific instructions take precedence for that app.

## Project map

- `backend/` — Go module (`adventurers-inn.com/m`) containing the HTTP gateway, gRPC services, shared models, and protobuf definitions.
- `frontend/manager/` — Next.js manager workspace.
- `frontend/tourist/` — Next.js tourist-facing client.
- `database/` — SQL setup and mock data.

The manager frontend calls the authenticated Gin gateway. The gateway validates Supabase access tokens and forwards them to Supabase/PostgREST so row-level security remains active. The manager activity log currently reads reservation-request records; payment and API-call activity do not yet have log endpoints.

## Prerequisites and setup

Use the Go version declared in `backend/go.mod` and Node.js/npm compatible with the frontend lockfiles.

### Manager frontend

1. Configure `NEXT_PUBLIC_SUPABASE_URL` and `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` in `frontend/manager/.env.local`.
2. Set `MANAGER_GATEWAY_URL` there if the gateway is not at `http://localhost:8080`.
3. Install and start:

   ```bash
   cd frontend/manager
   npm ci
   npm run dev
   ```

The manager app runs at `http://localhost:3000` by default. See `frontend/manager/README.md` for manager authentication, RLS, and API details. Manager accounts are provisioned separately; do not add account creation or service-role credentials to the client.

### Tourist frontend

Configure the Supabase URL and public key for the tourist app as described in `frontend/tourist/README.md`, then run:

```bash
cd frontend/tourist
npm ci
npm run dev
```

The tourist app also uses port 3000 by default; choose another port if running both apps at once.

### Go backend

From `backend/`, download dependencies and run focused tests/builds:

```bash
go mod download
go test ./internal/gateway
go build ./cmd/...
```

For the manager gateway, the relevant local services are:

| Program | Default address | Notes |
| --- | --- | --- |
| `cmd/health_server` | `:50051` | Gateway health-service dependency. |
| `cmd/reservation_service` | `:50052` | Uses `SUPABASE_ADDR`, default `localhost:50055`. |
| `cmd/supabase_client` | `:50055` | Loads `backend/.env.local` when started with `backend/` as the working directory. |
| `cmd/gateway` | `localhost:8080` | Requires `SUPABASE_URL` and `SUPABASE_KEY`; connects to the health and reservation services at `localhost:50051` and `localhost:50052`. |

Start each program in its own terminal. Keep `SUPABASE_URL` and `SUPABASE_KEY` in local environment configuration; never put real credentials in source, documentation, or frontend `NEXT_PUBLIC_*` variables. Do not use a production Supabase project for integration tests.

The property and payment services default `SUPABASE_ADDR` to `localhost:50051`, while `cmd/supabase_client` listens on `:50055`. When running those services against this Supabase gRPC server, explicitly set `SUPABASE_ADDR=localhost:50055`.

## Development and validation

- Read the app-local `AGENTS.md` before editing a frontend app. The current Next.js apps require agents to consult the installed Next.js documentation under that app's `node_modules/next/dist/docs/` for the APIs being changed.
- Keep changes surgical and follow the existing patterns in the affected package.
- Add focused tests for changed behavior. Prefer package-level Go tests and app-local lint/type checks before broader suites.
- Frontend commands are defined in each app's `package.json`: `npm run lint` and `npm run build`.
- `go test ./...` includes Supabase-backed integration tests. Run it only with an appropriate disposable/test database and required configuration; use focused tests for isolated changes.
- Treat protobuf `.proto` and generated `.pb.go` files as a pair. Check for the repository's generation workflow before changing either.
- Preserve Supabase RLS and authenticated-user token forwarding. Never introduce service-role keys or client-side authorization bypasses.
- Leave unrelated and pre-existing worktree changes untouched. Do not commit unless asked.
