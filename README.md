# Adventurer's Inn

Adventurer's Inn is a property and reservation management system for Philippine hospitality businesses. The repository contains a manager workspace, a tourist-facing client, Go HTTP/gRPC services, and Supabase-backed data storage.

> **Project status:** Manager property browsing and management, reservations, and reservation-request activity are connected to the backend. Channel sync and API access screens currently display illustrative mock data; live channel integrations, API key management, usage logs, and payment activity logs are not integrated. The tourist Explore page is a client shell; live property search and booking are not available yet.

## Features

### Manager workspace

- Supabase Auth login for provisioned manager accounts.
- Browse properties and filter by availability and property type.
- Add properties to the manager's listing with property details and availability.
- View reservations and expand or collapse each reservation's request list.
- Review reservation-request activity with 10 records per page, ascending/descending sorting, and pagination.
- Preview sample channel connections, synchronization activity, API endpoints, and usage in the Channel Sync and API Access screens; the sample records do not represent live services.
- Dashboard metrics, live channel integrations, API key management, payment logs, and API-call logs are reserved for future integrations.

Manager accounts are provisioned separately by an administrator. The manager login maps the assigned UUID to a synthetic email; the client does not create accounts or bypass row-level security. See [the manager guide](frontend/manager/README.md) for the account mapping and RLS requirements.

### Tourist client

- Supabase email/password authentication.
- Explore landing page and login flow.
- Live inventory search and booking are not connected to a backend endpoint yet.

### Backend

- Authenticated Gin HTTP gateway for manager and resource routes.
- gRPC health, reservation, property, payment, and Supabase client services.
- Supabase/PostgREST data access with the authenticated user's token forwarded so RLS policies continue to apply.
- Reservation requests stored in Supabase; the manager activity endpoint returns paginated request records.

## Architecture

```mermaid
flowchart LR
  Manager[Manager Next.js app] -->|Supabase Auth session| Auth[Supabase Auth]
  Manager -->|Bearer token| Gateway[Go Gin gateway :8080]
  Gateway -->|Validate token| Auth
  Gateway -->|User token and RLS| PostgREST[Supabase / PostgREST]
  Gateway -->|gRPC :50052| Reservation[Reservation service]
  Reservation -->|gRPC :50055| SupabaseClient[Supabase gRPC client]
  SupabaseClient --> PostgREST
  Gateway -->|gRPC :50051| Health[Health service]
  Tourist[Tourist Next.js app] -->|Public key and user session| Auth
```

The manager app calls the gateway from its server-side data layer. The gateway protects API routes with Supabase Auth and forwards the user's bearer token to PostgREST and downstream services. The health endpoint is `GET /health`.

The property and payment gRPC services are separate from the manager gateway's current route wiring. They are not required to run the manager property list, reservation list, or activity log.

## Step-by-step local setup

### 1. Install prerequisites

- Go version declared in [`backend/go.mod`](backend/go.mod) (currently Go 1.26.10).
- Node.js and npm compatible with the frontend lockfiles.
- A non-production Supabase project for local development and integration testing.

### 2. Configure Supabase

Create or select a development Supabase project, enable the auth providers required by the app, and configure its database schema and RLS policies. Apply the relevant SQL setup under [`database/`](database/); for example, [`create_reservation_requests.sql`](database/create_reservation_requests.sql) defines the reservation-request table and authenticated read policy.

Keep all keys in local environment files or a secret manager. Never commit credentials, expose a service-role key through a frontend `NEXT_PUBLIC_*` variable, or run integration tests against production.

### 3. Configure local environment

Create `frontend/manager/.env.local` with:

```dotenv
NEXT_PUBLIC_SUPABASE_URL=<development-project-url>
NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY=<development-publishable-key>
MANAGER_GATEWAY_URL=http://localhost:8080
```

The gateway process also needs `SUPABASE_URL` and `SUPABASE_KEY` in its environment. The `cmd/supabase_client` process loads `backend/.env.local` when it starts with `backend/` as its working directory. Do not copy secret values into this README.

For the tourist app, create `frontend/tourist/.env.local` with `NEXT_PUBLIC_SUPABASE_URL` and `NEXT_PUBLIC_SUPABASE_ANON_KEY`. Use the public anon/publishable key for the client.

### 4. Download backend dependencies

```bash
cd backend
go mod download
```

### 5. Start the manager backend

Start each required process from `backend/` in its own terminal:

```bash
go run ./cmd/supabase_client
```

```bash
go run ./cmd/health_server
```

```bash
go run ./cmd/reservation_service
```

Set `SUPABASE_URL` and `SUPABASE_KEY` in the gateway process environment, then run:

```bash
go run ./cmd/gateway
```

The services listen on gRPC ports `50055` (Supabase client), `50051` (health), and `50052` (reservation); the HTTP gateway listens at `http://localhost:8080`. Verify the health route with `curl http://localhost:8080/health`.

The optional property and payment services use ports `50054` and `50053`. Their current `SUPABASE_ADDR` defaults point to `localhost:50051`, while the Supabase gRPC client listens on `localhost:50055`; set `SUPABASE_ADDR=localhost:50055` when running either service against that client.

### 6. Start the manager app

```bash
cd frontend/manager
npm ci
npm run dev
```

Open [http://localhost:3000/login](http://localhost:3000/login). Manager users must already be provisioned in Supabase Auth and the `managers` table. For detailed auth and API behavior, see [`frontend/manager/README.md`](frontend/manager/README.md).

### 7. Start the tourist app (optional)

```bash
cd frontend/tourist
npm ci
npm run dev -- --port 3001
```

Open [http://localhost:3001](http://localhost:3001). The tourist app uses port 3000 by default; the command above avoids a port conflict with the manager app.

## API overview

The manager gateway routes require a valid Supabase access token unless noted otherwise:

| Route | Purpose |
| --- | --- |
| `GET /health` | Gateway health check; no manager token required. |
| `GET /properties` | List properties; accepts `is_rented` and `type` filters. |
| `POST /properties` | Create a property for the authenticated manager. The gateway assigns its ID, timestamp, and manager ownership. |
| `GET /reservations` | List reservations. |
| `GET /reservation-requests?page=1&sort=desc` | List 10 newest reservation requests per page; `sort` accepts `asc` or `desc`. |
| `GET /reservations/:id/requests` | List requests associated with a reservation. |
| `/tourists` and `/managers` | Authenticated resource CRUD routes. |

Payment and API-call activity endpoints are not currently available. Channel Sync and API Access screens use illustrative mock data rather than live integrations.

## Development and tests

Run focused checks from the corresponding package:

```bash
cd backend
go test ./internal/gateway
go build ./cmd/...
```

```bash
cd frontend/manager
npm run lint
npm run build
```

The tourist frontend also provides `npm run lint` and `npm run build`. `go test ./...` includes Supabase-backed integration tests; run it only with a disposable development/test project and the required schema/configuration.

## Repository guidance

Read [`AGENTS.md`](AGENTS.md) for agent setup and contribution rules. Frontend apps have their own `AGENTS.md` files; read the applicable one before changing app code.