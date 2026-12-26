# raqimetry-app (`api/app`)

**Single Entry Point / BFF (Backend for Frontend)** for the **raqimetry** ecosystem. It is the only backend service exposed publicly to the Angular frontend (`web/app`) via REST API (`:8080/raqimetry-app/v1`), acting as an orchestrator and gRPC proxy to the internal microservices `api/auth` (`:50051`) and `api/image` (`:50052`).

---

## Architecture & Communication Flow

```text
[ Browser / web/app (Angular :4200) ]
                 │
           REST API (:8080)
                 ▼
          ┌──────────────┐
          │   api/app    │  ◀── Single Public Entry Point (/raqimetry-app/v1)
          └──┬────────┬──┘
             │        │
      gRPC (:50051)  gRPC (:50052)
             ▼        ▼
     ┌──────────┐  ┌──────────┐
     │ api/auth │  │api/image │  ◀── Internal Only (not exposed to browser)
     └──────────┘  └──────────┘
             │
        SQL (:5432)
             ▼
   [ raqimetry-postgres ]
       (Schema: app)
```

* **Single Entry Point (BFF):** Consolidates CORS, security headers, authentication middleware, and future payload encryption/decryption in one place.
* **Internal gRPC Clients:** Communicates with `raqimetry-auth:50051` for authentication/token validation and `raqimetry-image:50052` for streaming file uploads, downloads, and deletions.
* **Separation of Concerns:** HTTP route registration and middleware live in `internal/handler/rest`, while request handling logic lives in `internal/handler/controller`.

---

## Tech Stack

* **Language & Framework:** Go 1.23, `go.uber.org/fx` (Dependency Injection & `fx.Lifecycle` for *graceful shutdown*), `go.uber.org/zap` (*structured logging*)
* **Minimal HTTP Engine:** Custom package `internal/engine` wrapping `gin.New()` inside `RequestHandler{Gin *gin.Engine}` **without Elastic APM**
* **gRPC Clients:** `google.golang.org/grpc`, Protobuf v3 (self-contained generated clients for `auth.v1.AuthService` and `image.v1.ImageService`)
* **Database:** PostgreSQL (`raqimetry-postgres:5432`, host `127.0.0.1:5433`) via `pgxpool` on the `app` schema
* **Database Migrations:** Golang CLI (`cmd/migrate/main.go`) powered by `golang-migrate/migrate/v4`

---

## Directory Structure

```text
api/app/
├── cmd/
│   ├── main.go                       # Uber fx entrypoint (HTTP server + gRPC clients)
│   └── migrate/main.go               # App schema migration CLI
├── internal/
│   ├── config/                       # Env loader, gRPC addresses/timeout & EnvSnapshot
│   ├── database/postgres.go          # pgxpool + fx.Lifecycle ping/close
│   ├── engine/engine.go              # Custom Gin engine (no APM) + default middleware
│   ├── grpcclient/                   # gRPC client connections to api/auth & api/image
│   ├── logger/                       # Zap logger wrapper
│   ├── middleware/                   # JWT auth guard via gRPC ValidateToken
│   ├── repository/app_repository.go  # CRUD queries for app schema tables
│   ├── service/app_service.go        # Business logic for profile, blog & portfolios
│   └── handler/
│       ├── controller/               # Dedicated controller package
│       │   ├── app_controller.go     # Profile, categories, tags, posts, portfolios
│       │   ├── auth_controller.go    # Auth proxy (login, refresh, logout, me)
│       │   └── media_controller.go   # Media proxy (gRPC streaming upload/download/delete)
│       └── rest/
│           └── routes.go             # Route registration & middleware wiring
├── migrations/                       # SQL migrations (init schema & portfolio seed data)
├── model/
│   ├── constant/                     # Local constants (APP_NAME, ERR_MESSAGE_RESULT, PANIC_TITLE, POST_STATUS_*, GRPC_CHUNK_SIZE, MAX_UPLOAD_SIZE)
│   └── dto/                          # DTO structs (Profile, Category, Tag, Post, Portfolio, PortfolioSection, AuthUser)
├── proto/
│   ├── auth/v1/                      # Self-contained auth.proto client & generated *.pb.go
│   └── image/v1/                     # Self-contained image.proto client & generated *.pb.go
├── Dockerfile
├── docker-compose.yml                # raqimetry-app service (network: raqimetry-net)
└── go.mod
```

---

## Key Implementation Details

### 1. Custom HTTP Engine (`internal/engine/engine.go`)
Wraps `gin.New()` without Elastic APM with the following default middleware order:
1. `RecoveryMiddleware(log)` — catches panics, logs them (`endpoint`, `panic`), and returns HTTP `500` JSON with `constant.ERR_MESSAGE_RESULT`.
2. `SecurityHeaderMiddleware(envSnap)` — enabled when `IsProd` is true (`X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Strict-Transport-Security`, `Cache-Control: no-store`, `Pragma: no-cache`).
3. `CORSMiddleware(envSnap)` — strict in `IsProd` using `AccessControlAllowOrigin`, open (`*`) in non-prod (`POST,HEAD,PATCH,OPTIONS,GET,PUT,DELETE`).
4. `OptionsShortCircuitMiddleware()` — immediately responds with HTTP `200 OK` for `OPTIONS` requests.
5. `RegisterPprof(envSnap, engine)` — `/debug/pprof/*` endpoints are only active when `!IsProd`.
6. `NoRoute` returns HTTP `404` JSON (`"message": "Page not found", "code": 404`) and `SetTrustedProxies(nil)`.
7. Base health check routes: `GET /raqimetry-app` and `GET /raqimetry-app/`.

### 2. REST API Endpoints (`/raqimetry-app/v1`)
* **Auth Proxy:** `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me` (protected).
* **Public Content:** `GET /profile`, `GET /categories`, `GET /tags`, `GET /posts`, `GET /posts/:slug`, `GET /portfolios`, `GET /portfolios/:id`, `GET /media/:id` (streams bytes from `api/image` via gRPC).
* **Admin (Protected via `api/auth` gRPC `ValidateToken`):**
  * Posts: `POST /admin/posts`, `PUT /admin/posts/:id`, `DELETE /admin/posts/:id`
  * Portfolios: `POST /admin/portfolios`, `PUT /admin/portfolios/:id`, `DELETE /admin/portfolios/:id`
  * Media: `POST /admin/media/upload` (multipart/form-data streamed via gRPC to `api/image`), `DELETE /admin/media/:id`

### 3. Database Schema (`app`)
* **`app.profile`**: Public CV profile summary and references to CV/portfolio PDF media IDs.
* **`app.categories`** & **`app.tags`**: Blog taxonomy tables.
* **`app.posts`** & **`app.post_tags`**: Blog articles (`draft`/`published`) with cover media references.
* **`app.portfolios`** & **`app.portfolio_sections`**: Portfolio projects, tech stack, repository URLs, cover/PDF media references, and structured project sections (seeded via `000002_seed_portfolio.up.sql`).

---

## Prerequisites & Setup

1. **External Docker Network & Dependencies:** Ensure `raqimetry-net`, `raqimetry-postgres`, `raqimetry-auth`, and `raqimetry-image` are running.
2. **Environment File:** The service reads its environment file from the separate `env` repository (`../../env/api-app.env`). Ensure it includes variables for the app port (`APP_PORT`), PostgreSQL connection (`raqimetry-postgres:5432`), and internal gRPC service addresses (`AUTH_GRPC_ADDR=raqimetry-auth:50051`, `IMAGE_GRPC_ADDR=raqimetry-image:50052`, `GRPC_TIMEOUT_SECONDS`).

---

## How to Run

### 1. Generate Protobuf Clients
Copy `auth.proto` from `api/auth/proto/auth/v1/` and `image.proto` from `api/image/proto/image/v1/` into `proto/`, update `option go_package` to `raqimetry-app/proto/auth/v1;authv1` and `raqimetry-app/proto/image/v1;imagev1`, then run:
```bash
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  proto/auth/v1/auth.proto

protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  proto/image/v1/image.proto
```

### 2. Run Database Migrations (from WSL2)
Override `DB_HOST` and `DB_PORT` to the host PostgreSQL port (`127.0.0.1:5433`) when running from outside the container:
```bash
DB_HOST=127.0.0.1 DB_PORT=5433 go run cmd/migrate/main.go -action=up
```
Check migration version or rollback:
```bash
DB_HOST=127.0.0.1 DB_PORT=5433 go run cmd/migrate/main.go -action=version
DB_HOST=127.0.0.1 DB_PORT=5433 go run cmd/migrate/main.go -action=down
```

### 3. Build & Run Container
```bash
docker compose up -d --build
```

---

## Testing & Verification

### 1. Health Check
```bash
curl -s [http://127.0.0.1:8080/raqimetry-app](http://127.0.0.1:8080/raqimetry-app) | jq
```

### 2. Public Endpoints
```bash
curl -s [http://127.0.0.1:8080/raqimetry-app/v1/profile](http://127.0.0.1:8080/raqimetry-app/v1/profile) | jq
curl -s [http://127.0.0.1:8080/raqimetry-app/v1/portfolios](http://127.0.0.1:8080/raqimetry-app/v1/portfolios) | jq
curl -s [http://127.0.0.1:8080/raqimetry-app/v1/posts](http://127.0.0.1:8080/raqimetry-app/v1/posts) | jq
```

### 3. Media Proxy Check
Open in a browser or fetch via `curl` using a valid media UUID from `media.files`:
```text
http://localhost:8080/raqimetry-app/v1/media/<FILE_UUID>
```