# Laravel for Go Application

This is an API-only Laravel for Go application that triages support tickets asynchronously using Google Cloud Gemini (`google.golang.org/genai`).

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers (`postgres`, `sqlite`), migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/api.go` — API route definitions (session, CSRF, auth, and throttling).
- `handlers/` — Resource-oriented request handler packages (`tickets`, `users`).
- `models/` — Database models, policies, and enums (`Ticket`, `ViewTicket`, `User`, `CurrentUser`).
- `services/` — Application services (`TicketTriager`, `GeminiTriager`) built in `services.New` and accessed via `services.From(ctx)`.
- `jobs/` — Queued background jobs (`TriageTicket`).
- `commands/` — Console commands and scheduled tasks.
- `database/` — Forward-only migrations, seeders, and factories.
- `tests/feature/` — HTTP feature tests and direct job tests using `tests.New(t)`.

## Commands

- Run tests: `go test -race ./...` (filter by name, e.g. `go test ./tests/feature -run TestOwnersCanViewTheirTicket`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Lint Go: `golangci-lint run ./...`
- Format Go: `gofmt -w .`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Keep a model's authorization policies and enums in the model file, and keep factories in `database/factories/`.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`).
- Write expressive, direct, idiomatic Go following [Effective Go](https://go.dev/doc/effective_go) and the [Google Go Style Guide](https://google.github.io/styleguide/go/). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.GetJSON`, `client.PostJSON`, etc.) with subsystem fakes (`queuetest.New`, swapping `services.From(client.Context()).Triager`), and test jobs directly with `client.Attempt(...)`.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
