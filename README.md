# laravel-go-google-cloud

A reference API built with [Laravel for Go](https://laravel.com/go) (`go.laravel.com`) and the Google Gen AI Go SDK ([`google.golang.org/genai`](https://pkg.go.dev/google.golang.org/genai)) for Cloud Run, PostgreSQL or [AlloyDB Express](https://docs.cloud.google.com/alloydb/docs/express-overview), and Gemini (Go `1.27+`, Apache-2.0).

Support ticket triage is the worked example: `POST /api/tickets` stores a ticket as `pending` and enqueues a background job, and a worker calls Gemini to classify it into typed Go enums (`priority`, `category`) with a one-sentence `summary`.

## Quickstart

Run the test suite locally with no Google Cloud credentials (uses `fakeTriager` and in-memory SQLite):

```bash
go test -race ./...
```

Run the API and queue worker locally against SQLite and live Gemini using [Application Default Credentials](https://docs.cloud.google.com/docs/authentication/application-default-credentials) (ADC):

```bash
gcloud auth application-default login

cp .env.example .env
# Set GOOGLE_CLOUD_PROJECT in .env
go run . key:generate
go run . migrate
go run . serve
```

In a second terminal, process queued `TriageTicket` jobs:

```bash
go run . queue:work
```

## Architecture and scope

- Mutating endpoints (`StoreTicket`, `RegisterUser`) validate request bodies with `r.Validate[T]()` (`validation.For`) and map only allowed fields onto `models.Ticket` and `models.User`. `Password` and `RememberToken` are hidden from JSON via `json:"-"`.
- `models.ViewTicket` returns `404` (`auth.DenyAsNotFound()`) when a user requests another user's ticket. API routes use Laravel's `EncryptCookies`, `StartSession`, and `ValidateCSRFToken` middleware alongside `auth.Session[models.User]{}` and per-route `middleware.ThrottlePerMinute` limits.
- `GeminiTriager` calls `google.golang.org/genai` with `genai.BackendVertexAI` and ADC. `ParseDecision` decodes JSON with `DisallowUnknownFields()` and checks `TicketPriority.IsValid()` and `TicketCategory.IsValid()`. Invalid or hallucinated outputs route to `needs_review`; transient provider errors retry (`Tries: 3`, backoff `10s`/`1m`, timeout `60s`) before `TriageTicket.Failed` marks them `needs_review`.
- `TriageTicket.Ticket` uses `` `queue:"model"` `` so the queue stores only the primary key and reloads a fresh row before `Handle` runs.
- `bootstrap/app.go` registers both `postgres.Driver` (PostgreSQL / [AlloyDB Express](https://docs.cloud.google.com/alloydb/docs/express-overview)) and pure-Go `sqlite.Driver` (local dev and tests). Go migrations compile into the single `CGO_ENABLED=0` binary.

This repo is API-only: it has no frontend UI, no multi-tenant organizations, and no bearer-token guard (auth uses encrypted session cookies). If you only need enum classification without a generated summary, consider the [Gemini Decisions API](https://aistudio.google.com/docs/decisions-api) (`gemini-decision-1`) instead of `GenerateContent`.

## API and configuration

### Endpoints

| Method | Path | Auth | Rate limit | Description |
| --- | --- | --- | --- | --- |
| `GET` | `/up` | Public | None | Health check |
| `POST` | `/api/register` | Public | `10/min` | Register a user (`name`, `email`, `password`) and start a session |
| `POST` | `/api/tickets` | Session | `30/min` (per user) | Create a `pending` ticket (`subject`, `body`) and enqueue triage |
| `GET` | `/api/tickets/{ticket}` | Session (owner) | `120/min` (per user) | Fetch a ticket owned by the authenticated user |

### Environment variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `APP_KEY` | Yes | None | Encryption key for session cookies (`go run . key:generate`) |
| `APP_URL` | Prod | `http://localhost:8000` | Public service URL, checked by `TrustHosts` in production |
| `GOOGLE_CLOUD_PROJECT` | Yes | None | GCP project ID for Gemini requests |
| `GOOGLE_CLOUD_LOCATION` | No | `global` | Gemini endpoint location (`global` or a region such as `us-central1`) |
| `GEMINI_MODEL` | No | `gemini-4-hydrogen` | Gemini model ID |
| `DATABASE_URL` | Yes | `sqlite:storage/database.sqlite` | Database URL (`sqlite:...` or `postgres://...`) |
| `SESSION_DRIVER` | No | `cookie` (`database` in `.env.example`) | Session backend; set to `database` for multi-instance Cloud Run |
| `CACHE_STORE` | No | `memory` (`database` in `.env.example`) | Cache/throttle backend; set to `database` for shared rate limits |

Google Cloud authentication uses ADC only, without API keys or service account JSON files.

## Testing and linting

```bash
# Unit & HTTP feature tests (offline, with race detector)
go test -race ./...

# Opt-in live Gemini integration test (requires ADC + GOOGLE_CLOUD_PROJECT)
go test -tags=integration ./tests/feature -run TestTriageJobCallsLiveGeminiPlatform -v

# Formatting, static analysis, and linting
test -z "$(gofmt -l .)"
go vet ./...
golangci-lint run ./...
```

## Deploy to Cloud Run

The multi-stage `Dockerfile` builds a static `CGO_ENABLED=0` Linux binary on `golang:1.27` and copies it into `debian:trixie-slim` with `ca-certificates` and a non-root user (`appuser`, UID/GID `1001`).

### 1. Build and push the image

Make sure an Artifact Registry Docker repository exists in your region, then build locally or with Cloud Build (`.gcloudignore` reuses `.dockerignore` and excludes `.env`):

```bash
docker build -t laravel-go-google-cloud .

# Or build in Google Cloud Build with BuildKit enabled:
gcloud builds submit \
  --config cloudbuild.yaml \
  --substitutions=_IMAGE=<REGION>-docker.pkg.dev/<PROJECT>/<REPO>/laravel-go-google-cloud:latest .
```

### 2. IAM and secrets

Grant the Cloud Run runtime service account `roles/aiplatform.user` (for keyless ADC access to Gemini) and `roles/secretmanager.secretAccessor` (to mount secrets).

Store `DATABASE_URL` and `APP_KEY` in Secret Manager:

- Generate `APP_KEY` without modifying `.env` using `go run . key:generate --show`.
- For AlloyDB Express or PostgreSQL, set `DATABASE_URL` to `postgres://postgres:<PASSWORD>@<HOST>:5432/<DB>?sslmode=require` (use Private Service Connect or the AlloyDB Auth Proxy for private networking). Laravel Go selects the PostgreSQL driver automatically from the `postgres://` scheme.

### 3. Migrate, deploy the service, and run the worker

The container image excludes `.env`, so pass `SESSION_DRIVER=database` and `CACHE_STORE=database` explicitly if you want shared sessions and rate limits across instances. Set `APP_URL` to your service's deterministic Cloud Run URL (`https://<SERVICE>-<PROJECT_NUMBER>.<REGION>.run.app`) so `TrustHosts` accepts requests in production (`m.Proxies = []string{"*"}` is set in `bootstrap/app.go`).

Run migrations once per release as a Cloud Run Job:

```bash
gcloud run jobs deploy laravel-go-migrate \
  --region=<REGION> \
  --image=<IMAGE> \
  --command=laravel-go-google-cloud \
  --args=migrate,--force \
  --set-env-vars=GOOGLE_CLOUD_PROJECT=<PROJECT> \
  --set-secrets=DATABASE_URL=<DB_SECRET>:latest,APP_KEY=<KEY_SECRET>:latest \
  --execute-now --wait
```

Deploy the API service:

```bash
gcloud run deploy laravel-go-google-cloud \
  --region=<REGION> \
  --image=<IMAGE> \
  --allow-unauthenticated \
  --set-env-vars=GOOGLE_CLOUD_PROJECT=<PROJECT>,GOOGLE_CLOUD_LOCATION=global,GEMINI_MODEL=gemini-4-hydrogen,SESSION_DRIVER=database,CACHE_STORE=database,APP_URL=https://laravel-go-google-cloud-<PROJECT_NUMBER>.<REGION>.run.app \
  --set-secrets=DATABASE_URL=<DB_SECRET>:latest,APP_KEY=<KEY_SECRET>:latest
```

Run the always-on queue worker as a Cloud Run Worker Pool:

```bash
gcloud run worker-pools deploy laravel-go-worker \
  --region=<REGION> \
  --image=<IMAGE> \
  --command=laravel-go-google-cloud \
  --args=queue:work \
  --instances=1 \
  --set-env-vars=GOOGLE_CLOUD_PROJECT=<PROJECT>,GOOGLE_CLOUD_LOCATION=global,GEMINI_MODEL=gemini-4-hydrogen \
  --set-secrets=DATABASE_URL=<DB_SECRET>:latest,APP_KEY=<KEY_SECRET>:latest
```

If you prefer scale-to-zero over continuous polling, drain queued jobs on demand or on a schedule with a Cloud Run Job instead:

```bash
gcloud run jobs deploy laravel-go-worker \
  --region=<REGION> \
  --image=<IMAGE> \
  --command=laravel-go-google-cloud \
  --args=queue:work,--stop-when-empty \
  --set-env-vars=GOOGLE_CLOUD_PROJECT=<PROJECT>,GOOGLE_CLOUD_LOCATION=global,GEMINI_MODEL=gemini-4-hydrogen \
  --set-secrets=DATABASE_URL=<DB_SECRET>:latest,APP_KEY=<KEY_SECRET>:latest \
  --execute-now --wait
```

### 4. Smoke test

Because `/api/*` enforces `ValidateCSRFToken` and has no public `GET` endpoint to mint an `XSRF-TOKEN` cookie, non-browser clients like `curl` need to pass `Sec-Fetch-Site: same-origin` on mutating requests:

```bash
BASE_URL=https://laravel-go-google-cloud-<PROJECT_NUMBER>.<REGION>.run.app

curl -sS "$BASE_URL/up"
curl -sS -c cookies.txt -X POST "$BASE_URL/api/register" \
  -H 'Content-Type: application/json' -H 'Accept: application/json' -H 'Sec-Fetch-Site: same-origin' \
  -d '{"name":"Test User","email":"user@example.com","password":"Correct-Horse-Battery-Staple-99!"}'

curl -sS -b cookies.txt -X POST "$BASE_URL/api/tickets" \
  -H 'Content-Type: application/json' -H 'Accept: application/json' -H 'Sec-Fetch-Site: same-origin' \
  -d '{"subject":"Cannot reset password","body":"The password reset link expired before I could use it."}'

# After the worker processes the job, status updates from "pending" to "triaged":
curl -sS -b cookies.txt -H 'Accept: application/json' "$BASE_URL/api/tickets/1"
```

Project conventions for AI coding agents live in [AGENTS.md](AGENTS.md).

## License

Apache-2.0. See [LICENSE.md](LICENSE.md) and [NOTICE](NOTICE).
