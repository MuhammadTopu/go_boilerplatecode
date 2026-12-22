# Go Boilerplate

A starting point for Go backend services: an HTTP API, a background worker and the tooling around them, in one binary.

It gives you:

- an HTTP API built on **Gin**, wired together with **Uber Fx**
- **Postgres** through GORM, with **Goose** SQL migrations
- background jobs with **Asynq** on Redis, in a separate worker process
- JWT authentication with user roles, plus a system admin you can create from the CLI
- S3-compatible file storage (RustFS locally; AWS S3, R2 or MinIO in production)
- Prometheus metrics, JSON logs, request IDs, CORS and an optional Redis rate limiter
- Docker, docker-compose (app, worker, infrastructure, monitoring) and GitHub Actions

---

## Contents

1. [Quick start](#quick-start)
2. [Start a new project from this template](#start-a-new-project-from-this-template)
3. [Commands](#commands)
4. [Project layout](#project-layout)
5. [How it fits together](#how-it-fits-together)
6. [Adding a feature module](#adding-a-feature-module)
7. [Background jobs](#background-jobs)
8. [Database and migrations](#database-and-migrations)
9. [Authentication and roles](#authentication-and-roles)
10. [Responses and errors](#responses-and-errors)
11. [Configuration](#configuration)
12. [Testing](#testing)
13. [Docker and deployment](#docker-and-deployment)
14. [Monitoring](#monitoring)
15. [Removing what you don't need](#removing-what-you-dont-need)

---

## Quick start

You need Go 1.26+ and Docker.

```bash
cp .env.example .env           # local settings; change JWT_SECRET
make infra                     # postgres, redis and rustfs in docker
make migrate                   # create the tables
make server                    # API on http://localhost:4000
make worker                    # in another terminal: background jobs
```

`make dev` runs the server with hot reload instead. It needs [air](https://github.com/air-verse/air): `go install github.com/air-verse/air@latest`.

Try it:

```bash
curl localhost:4000/health

curl -X POST localhost:4000/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Jane","email":"jane@example.com","password":"password123"}'

curl -X POST localhost:4000/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"jane@example.com","password":"password123"}'
# → {"data":{"token":"eyJ..."}, ...}

curl localhost:4000/api/auth/me -H "Authorization: Bearer <token>"
```

Registering also queues a welcome job. The worker logs `welcome_task` when it runs it.

To create an admin, set `SYSTEM_ADMIN_EMAIL` and `SYSTEM_ADMIN_PASSWORD` in `.env` and run `make seed`. Or run:

```bash
go run ./cmd/main.go admin create --email admin@example.com --password 'a-strong-pass'
```

---

## Start a new project from this template

1. Copy this folder, then run `git init` in the copy.
2. Rename the Go module, which updates `go.mod` and every import:
   ```bash
   make rename module=github.com/acme/billing-service
   ```
3. Replace the remaining placeholder names:
   - `APP_NAME` in `.env.example`
   - the `myapp` metrics namespace in `internal/modules/metrics/metrics.go`
   - the image name in `docker-compose.yml`
4. Delete the parts you don't need (see [the last section](#removing-what-you-dont-need)) and this README's quick start.

---

## Commands

Everything ships as one binary with subcommands ([Cobra](https://github.com/spf13/cobra)). In development, run them with `go run ./cmd/main.go <command>`; in Docker, `./app <command>`.

| Command | What it does |
|---|---|
| `server` | Starts the HTTP API |
| `worker` | Starts the background job worker |
| `migrate up` / `down` / `status` / `reset` | Applies, rolls back or lists migrations |
| `migrate create <name> [sql\|go]` | Creates a new migration file in `migrations/` |
| `seed` | Creates the system admin from the `SYSTEM_ADMIN_*` variables; safe to run on every deploy |
| `admin create --email --password [--name]` | Creates a system admin by hand |

`make help` lists the Makefile shortcuts for these, plus `test`, `lint`, `build`, `docker` and `rename`.

---

## Project layout

```
cmd/
  main.go              root command; registers the subcommands
  server/  worker/     the two long-running processes
  migrate/ seed/ admin/
internal/
  app/                 Fx wiring: BaseModules (shared) + BaseHTTPModules (server only)
  config/              Config struct, read from env vars / .env
  routes/              global routes (/health, /metrics), HTTP server start/stop
  middleware/          JWT auth, RequireType, CORS, request ID, request log, metrics
  modules/             one folder per feature
    auth/              register, login, me, system-admin helpers
      task/            the auth module's background jobs
    user/              admin-only user management
    metrics/           Prometheus collectors
  repository/          database access (GORM)
  model/               GORM models
  apperr/              typed errors → JSON error responses
  asynq/               job queue client, worker server, task → handler mux
  utils/               HTTP and auth helpers for handlers
pkg/                   infrastructure that doesn't depend on your business code
  ORM/ redis/ logger/ s3client/ ratelimiter/ utils/ lib/
migrations/            Goose SQL migrations
infra/monitoring/      Prometheus, Loki, Promtail and Grafana config
```

`internal/` holds this service's code. `pkg/` holds code you could reuse in another service unchanged.

---

## How it fits together

### Dependency injection with Fx

You don't build objects by hand. Each package registers constructors with [Fx](https://uber-go.github.io/fx/), and Fx calls them in the right order:

```go
// a constructor declares what it needs as parameters...
func NewAuthService(logger *zap.Logger, userRepo *repository.UserRepository,
    config *config.Config, asynqClient *asynq.Client) *AuthService

// ...and a module tells Fx about it
var Module = fx.Module("auth", fx.Provide(NewAuthService))
```

There are two groups of modules:

- **`app.BaseModules()`**: config, logger, Redis, S3, the job-queue client, the repositories, the services and the DB. The server and the worker both load these.
- **`app.BaseHTTPModules()`**: middleware, the rate limiter, controllers and routes. Only the server loads these.

Fx builds a constructor only when something needs its result. So the worker never builds controllers, and the server never builds job handlers.

### A request, end to end

```
request
  → global middleware   CORS, rate limit (GinServer), request ID, request log, metrics (routes.SetupRouter)
  → route middleware    auth.Handle(), RequireType(...)
  → controller          binds and validates input, calls the service, writes the response
  → service             business rules, transactions, enqueues jobs
  → repository          GORM queries
  → Postgres
```

Keep each layer to its own job. Controllers deal with HTTP and nothing else. Services know nothing about Gin. Repositories hold no business rules.

---

## Adding a feature module

As an example, here is how to add `posts`.

**1. Migration**

```bash
make migration name=create_posts
```

```sql
-- migrations/2026..._create_posts.sql
-- +goose Up
CREATE TABLE posts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title      TEXT NOT NULL
);
-- +goose Down
DROP TABLE posts;
```

**2. Model**: `internal/model/post_model.go`

```go
type Post struct {
    BaseModel                      // id, created_at, updated_at, deleted_at
    UserID uuid.UUID `json:"user_id"`
    Title  string    `json:"title"`
}
```

**3. Repository**: `internal/repository/post_repository.go`. Then add `NewPostRepository` to `repository.Module`.

```go
type PostRepository struct{ db *gorm.DB }

func NewPostRepository(db *gorm.DB) *PostRepository { return &PostRepository{db} }

func (r *PostRepository) Create(ctx context.Context, p model.Post) (model.Post, error) {
    err := r.db.WithContext(ctx).Create(&p).Error
    return p, err
}
```

**4. Module folder**: `internal/modules/post/`

```go
// module.go: services, loaded by server and worker
var Module = fx.Module("post", fx.Provide(NewPostService))

// http_module.go: controllers and routes, server only
var HTTPModule = fx.Module("post-http",
    fx.Provide(NewPostController),
    fx.Invoke(RegisterRoutes),
)

// routes.go
func RegisterRoutes(r *gin.Engine, c *PostController, auth *middleware.AuthMiddleware) {
    g := r.Group("/api/posts", auth.Handle())
    g.POST("", c.Create)
}
```

Write the service and controller following `internal/modules/auth`. It shows request validation, `apperr` errors and the `utils.OK` responses.

**5. Register the module** in `internal/app/app.go` (`post.Module`) and `internal/app/httpapp.go` (`post.HTTPModule`).

`cmd/server/server_test.go` checks that the whole dependency graph resolves without starting Postgres or Redis. If you forget a `Provide`, `go test ./...` fails and names the missing type.

---

## Background jobs

Jobs use [Asynq](https://github.com/hibiken/asynq): the API enqueues tasks in Redis and the `worker` process runs them. `internal/modules/auth/task/welcome.go` is a complete example. To add a job:

1. **Define it** next to the module that owns it: a type name, a payload, a constructor and a handler.
   ```go
   const TypeInvoiceEmail = "billing:invoice_email"

   func NewInvoiceEmailTask(p InvoicePayload) (*asynq.Task, error) { ... }

   func (h *InvoiceHandler) Handle(ctx context.Context, t *asynq.Task) error { ... }
   ```
2. **Provide the handler** in `internal/asynq/registry.go`.
3. **Route the type to it** in `internal/asynq/mux.go`: `mux.HandleFunc(TypeInvoiceEmail, h.Handle)`.
4. **Enqueue it** from a service through the injected `*asynq.Client`:
   ```go
   task, _ := NewInvoiceEmailTask(p)
   s.asynqClient.EnqueueContext(ctx, task, asynq.Queue("default"), asynq.MaxRetry(5))
   ```

If a handler returns an error, Asynq retries the task with backoff. Wrap the error with `asynq.SkipRetry` when a retry can't succeed, such as a payload that doesn't parse.

The worker has three queues: `critical` (weight 5), `default` (3) and `low` (2). It runs 10 tasks at once. Change both in `internal/asynq/server.go`.

---

## Database and migrations

- Migrations are plain SQL files in `migrations/`, applied by [Goose](https://github.com/pressly/goose). They are the only source of truth for the schema; GORM's `AutoMigrate` is not used.
- `migrate up` creates the database first if it doesn't exist.
- The Docker image includes `migrations/`, so `./app migrate up` works inside a container. To run it with docker compose: `docker compose run --rm migrate`.
- The three starter tables:
  - `users`
  - `accounts`: for OAuth logins
  - `ucodes`: for verification or reset codes

  Only `users` has Go code. Delete the other two migrations if you don't need them.
- Models embed `model.BaseModel` (UUID `id`, timestamps, soft delete through `deleted_at`).
- Pass the request context into every query: `r.db.WithContext(ctx)`.
- Always pass values as bound parameters: `First(&u, "id = ?", id)`. Never write `First(&u, id)` with a string; GORM treats a bare string as SQL.

---

## Authentication and roles

| Endpoint | Access |
|---|---|
| `POST /api/auth/register` | public; creates a user with `type = user` |
| `POST /api/auth/login` | public; returns a JWT that lasts 24 hours |
| `GET /api/auth/me` | any logged-in user |
| `GET/POST /api/users` | `system_admin` only |
| `GET /health`, `GET /metrics` | public |

- Tokens are HS256 JWTs signed with `JWT_SECRET`. They carry `user_id`, `user_type` and `typ: access`.
- `auth.Handle()` checks the token and puts `user_id` and `user_type` into the Gin context. Read the user ID with `utils.GetUserID(ctx)`.
- `middleware.RequireType("system_admin", ...)` lets only those user types through. Add new roles as constants next to `model.UserTypeSystemAdmin`.
- Passwords are hashed with bcrypt (cost 12). The login error never says whether the email or the password was wrong.

---

## Responses and errors

Every response has the same shape:

```json
{ "success": true,  "message": "Login successful", "data": { ... } }
{ "success": false, "message": "Invalid credentials" }
```

In controllers:

- Write success responses with `utils.OK(ctx, msg, data)` or `utils.CreatedWithData(ctx, msg, data)`.
- Bind request bodies with `utils.BindJSON(ctx, &req)`.
- Send every error through `apperr.Respond(ctx, err)`.

Services return `apperr` values when the client should see the message:

```go
return apperr.NotFound("Post not found")
return apperr.Conflict("Already exists", current)   // data is included in the response
```

`apperr.Respond` turns errors into responses:

- an `*apperr.Error` gets its own status and message
- `gorm.ErrRecordNotFound` becomes a 404
- any other error becomes a 500 with a generic message, and the real error is logged

Validate request bodies with [ozzo-validation](https://github.com/go-ozzo/ozzo-validation) by adding a `Validate()` method on the request struct; see `auth_request.go`.

---

## Configuration

Settings come from environment variables. Outside Kubernetes, a local `.env` is read first; variables already set in the environment take priority over it. Add a setting by adding a field to `internal/config/app.go`, then inject `*config.Config` wherever you need it.

| Variable | Default | Purpose |
|---|---|---|
| `APP_NAME` | `go-boilerplate` | |
| `PORT` | `4000` | HTTP port |
| `JWT_SECRET` | `secret` | **set this in every environment** |
| `DATABASE_URL` | `postgres://user:pass@localhost:5432/testdemo` | Postgres DSN |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis URL (`rediss://` for TLS); used by jobs and the rate limiter |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION`, `AWS_BUCKET`, `AWS_ENDPOINT`, `AWS_URL` | | S3-compatible storage |
| `MAIL_*` | | SMTP settings (no mailer is wired in yet) |
| `RATE_LIMIT_ENABLED` | `false` | per-IP limit on every route |
| `RATE_LIMIT_MAX_REQUESTS`, `RATE_LIMIT_DURATION` | `10`, `1m` | |
| `SYSTEM_ADMIN_EMAIL`, `SYSTEM_ADMIN_PASSWORD`, `SYSTEM_ADMIN_NAME` | | used by `seed`; leave empty to skip |

The config is decoded in strict mode, so a malformed value such as `PORT=abc` stops the app at startup.

---

## Testing

```bash
make test     # go test ./... -race
make lint     # go vet + gofmt check
```

- `cmd/server/server_test.go` checks the full dependency graph with `fx.ValidateApp`. It needs no database.
- Services take small interfaces where it helps testing. For example, `auth.SystemAdminStore` lets the tests use an in-memory store; see `system_admin_test.go`.
- `middleware/auth_middleware_test.go` shows how to test a route with `httptest` and a signed token.

CI runs build, vet, gofmt and the race-enabled tests on every push and pull request.

---

## Docker and deployment

The `Dockerfile` builds a static binary on `golang:1.26-alpine` and runs it on `distroless/base-debian12:nonroot`, listening on port 4000. The image includes `migrations/`. The default command is `server`; pass `worker`, `migrate up` and so on to run something else.

```bash
docker compose up -d --build              # app + worker + postgres + redis + rustfs
docker compose run --rm migrate           # apply migrations
docker compose --profile monitoring up -d # add prometheus, grafana, loki, exporters
```

In compose, the app and worker read `.env` if it exists. Compose then sets `DATABASE_URL`, `REDIS_URL` and `AWS_ENDPOINT` to the container hostnames.

A deploy typically runs these steps in order:

1. `./app migrate up`
2. `./app seed`, which is safe to repeat
3. roll out `server` and `worker` as separate deployments, so each can scale on its own

The server answers `GET /health` for liveness and readiness probes, and both processes shut down cleanly on SIGTERM.

**GitHub Actions** (`.github/workflows/`):

- `test.yaml` runs build, vet, gofmt and tests on pushes and pull requests.
- `deploy.yml` runs on pushes to `main`: tests first, then `build-and-push.yaml`, which pushes `ghcr.io/<owner>/<repo>:<sha>` and `:latest`.
- Add your own deploy step at the end of `deploy.yml`, e.g. kubectl, helm, SSH or a GitOps manifest bump.

---

## Monitoring

- **Metrics:** `GET /metrics` exposes request counts, latency, in-flight requests and request/response sizes per route, under the `myapp_http_*` namespace.
- **Logs:** JSON lines from [zap](https://github.com/uber-go/zap) on stdout, one per request, with the method, route, status, latency and request ID. Each response carries the request ID in the `X-Request-ID` header.
- **Stack:** `docker compose --profile monitoring up -d` starts:
  - Prometheus on :9090, scraping the app and the node, Redis and Postgres exporters
  - Loki, with Promtail shipping every container's logs to it
  - Grafana on :3000 (`admin` / `admin`), with Prometheus and Loki already added as data sources

  The configs live in `infra/monitoring/`.

---

## Removing what you don't need

| Don't need | Remove |
|---|---|
| Background jobs | `cmd/worker`, `internal/asynq`, `internal/modules/auth/task`, and `asynqfx.Module` in `app.go`. Also take the `asynq.Client` out of `AuthService` and the enqueue from `Register`. |
| File storage | `pkg/s3client`, `internal/utils/fileupload.go`, `s3client.Module` in `app.go`, the `rustfs` service |
| Rate limiter | `pkg/ratelimiter`, `ratelimiter.Module` in `httpapp.go`, and its parameter in `GinServer`. The server then no longer needs Redis at startup. |
| Public signup | the `/register` route in `auth_routes.go` |
| Monitoring stack | the `monitoring` services in compose and `infra/monitoring/`. Keep `/metrics`; it costs nothing. |

After removing something, run `go mod tidy && go test ./...`. The wiring test will name anything still referencing what you removed.
