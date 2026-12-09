# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Concepts are the core of this app

This app is designed with Daniel Jackson's concepts (*The Essence of Software*). Every user-facing feature is a clear concept, which is a freestanding unit with a name, a purpose, state, actions, and operational principles. Concepts are what users learn, what the code is organized around, and what the in-app guide explains. Getting the concept right matters more than any implementation detail, so design the concept before writing code, and treat a feature that doesn't fit a clear concept as a design problem to resolve with the user, not something to bolt on.

- **Load the `building-concepts` skill before adding or changing any user-facing feature**, concept, action, principle, or synchronization.
- **Prefer familiar concepts** that users already know from other apps (Bookmark, Reader view, Download) over inventing new ones.
- **One concept, one purpose.** A purpose is a user need, written in plain words. If a feature has two purposes, it's two concepts; if it duplicates an existing concept's purpose, extend that concept instead.
- **Concepts are independent, in Go and in React.** A concept never imports another concept and refers to other things only by ID. Concepts are connected only by synchronizations in `syncs/`, and on screen only by pages.
- **The code is the documentation.** Every purpose, action, principle and sync carries a plain-English sentence, because `/guide` and `laravel concepts` are generated from them. Don't write separate docs: the `Spec` says what a concept is, and its `JOURNAL.md` says why it's designed that way.
- **Principles are tested.** Every operational principle needs a scenario in the concept's `TestPrinciples`. The first principle is the main one: the user guide shows it alone, so it must be one sentence.
- **Internal mechanisms get the same discipline.** Work users don't need to know about goes in a mechanism with its own clear purpose, principles and actions, not hidden inside a concept. Users see concepts in `/guide`; developers see concepts and mechanisms in `/guide/internals` (grant access with `laravel users:developer EMAIL`).

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `concept/` — The `concept.Spec`/`concept.App` types and `concepttest` checks for describing the app as Daniel Jackson's concepts.
- `concepts/<name>/` — One freestanding concept per package: its `Spec` (purpose, state, actions, operational principles), its own models and tables, its actions, and the past-tense events each action dispatches. Its `JOURNAL.md` records why it is designed that way; `syncs/JOURNAL.md` does the same for the synchronizations.
- `mechanisms/<name>/` — Mechanisms: concepts whose users are other code, such as `speech` (the text-to-speech client). Same `Spec`, principle tests and `JOURNAL.md` as a concept, but shown only in the developer guide (`/guide/internals`). Concepts list the mechanisms they import in `Uses`; mechanisms never import concepts or each other, and syncs never name them.
- `syncs/` — The composition (`syncs.App`): which concepts the app includes, in dependence order, and the synchronizations between them. The only package that imports more than one concept.
- `public/sw.js` — The service worker: the device half of the Download concept. It keeps what `/downloads` lists and serves it offline. The app must be opened over HTTPS (for example through Tailscale Serve) for it to run.
- `models/` — The `User` model (and `CurrentUser`), which belongs to authentication rather than any concept.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `listeners/` — `listeners.All`, which is `syncs.App.Listeners()`. Concept events live in their concept package.
- `database/` — Migrations, seeders, and factories.
- `resources/js/ui/` — Generic widgets that know nothing about any concept.
- `resources/js/concepts/<key>/` — Each concept's components and its `gestures.tsx` (which component performs each action, shown in `/guide`). They import only their own folder and `@/ui`, and never call the server; a lint rule enforces this.
- `resources/js/pages/` — Inertia React pages: the frontend's composition. They call the server and connect concepts' components, as `syncs/` does in Go.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Print the app's concepts and synchronizations: `laravel concepts`
- Regenerate the frontend's types from the Go page props and specs: `laravel types` (`npm run build` runs it; a test fails if it's stale)
- Run app commands: `laravel <command>` (on PATH in login shells, from `~/.laravel/bin`; e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `building-concepts` — Designing features as concepts, concept packages and specs, synchronizations, device actions, and principle tests.
- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
