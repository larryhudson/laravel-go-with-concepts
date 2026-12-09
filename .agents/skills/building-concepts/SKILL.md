---
name: building-concepts
description: Designs and builds user-facing features as Daniel Jackson concepts in this app — a concept package with its Spec, actions, events and principle tests, plus synchronizations in syncs/. Use when adding a feature, adding or changing a concept, an action, an operational principle or a synchronization, or when /guide or `laravel concepts` output is wrong.
---

# Building with Concepts

Every user-facing feature is a concept (Jackson, *The Essence of Software*): a freestanding unit with a name, purpose, state, actions and operational principles. Concepts are composed only through synchronizations in `syncs/`. The `/guide` page and `laravel concepts` are generated from the specs, so the spec is the documentation; never write separate docs for a concept.

Working examples: `concepts/bookmark` (smallest), `concepts/reader` (queued work, queries), `concepts/narration` (external service), `concepts/download` (actions that run on the device).

## 1. Design before code

For Jackson's criteria in more depth (what makes a good purpose, kinds of composition, over- and under-synchronization, overloading, integrity) and a design checklist, read [reference/essence-of-software.md](reference/essence-of-software.md).

Read the concept's `JOURNAL.md` (and `syncs/JOURNAL.md`) before changing a concept, so you don't undo a deliberate decision. Agree these with the user before writing code:

- **Familiar first.** Name a concept people already know from another app (Bookmark, Reader view, Download). Invent one only when no familiar concept fits.
- **Purpose:** one user-facing sentence about a need ("Read and listen without a connection."). If two purposes come out, it's two concepts.
- **Operational principle:** the archetypal scenario showing how the actions fulfil the purpose ("After you…, …"). No compelling principle means it isn't a concept. List the main one first, as one sentence: the user guide shows only the purpose and that sentence, with the rest behind a toggle.
- **Generic:** refer to other things by ID only (`Types: []string{"Item"}`), never by another concept's type.
- **Synchronizations:** which existing actions should trigger this concept's actions, and the reverse. Ask whether each one is too much (takes control from the user, floods a slow service) or too little (leaves orphaned state, such as data outliving its bookmark).
- Ask the user about real choices (automatic vs. a button, per device vs. per account); default to the less automatic option.

## 2. The concept package

`concepts/<name>/<name>.go` holds, in this order:

```go
var Spec = concept.Spec{
	Name:    "Narration",
	Types:   []string{"Item"},
	Purpose: "Listen to an article instead of reading it.",
	State:   `recording: Item -> Recording`, // developer sketch, Jackson notation; never shown to users
	Actions: []concept.Action{
		{Func: Narrate, Summary: "Starts making a recording of an article, or reuses the one it already has."},
		{Func: Forget, Summary: "Drops the recording for an article."},
	},
	Principles: []concept.Principle{
		{ID: "listen", Says: "After you ask to listen to an article, it starts playing within seconds."},
	},
}
```

- **Models and tables** live in the package, never in `models/`. Prefix table names with the concept when the plain plural is ambiguous (`reader_articles`); use `TableName()`. Item columns are plain `BigInteger("item_id")` with no foreign key: cleanup happens through a synchronization.
- **Actions** are exported `func(ctx context.Context, ...) error` (or `(T, error)`) that change state and then `event.Dispatch` a past-tense event declared in the same package (`Saved`, `Removed`, `Forgotten`). An action that runs in the browser or service worker uses `{Device: "save", Summary: ...}` instead of `Func`; it's shown in the guide but can't be used in syncs or checked by the build.
- **Queries** (`Find`, `List`, `ForItems`) are plain exported functions that are not listed in `Actions`.
- **Summaries and principle text** are user-facing: plain words, no code terms, describing what happens for the user.
- **Never import another concept package.** `concepttest.Independent` fails the build if you do. External clients go in their own package (like `tts/`) wired through `services`, because `services` can't import a concept.

Generate migrations with `laravel make:migration create_<table>_table` (run it through `bash -lc` so `~/.laravel/bin` is on PATH), then fill in the schema.

## Mechanisms

When a concept needs work its users don't need to understand (talking to a service, parsing pages, caching), put that work in a mechanism at `mechanisms/<name>/` rather than inside the concept. A mechanism is a concept whose users are other code: it has a `Spec` with a purpose written for its callers, actions (method expressions such as `(*Client).Generate` work), principles with a `TestPrinciples`, and a `JOURNAL.md`. Add it to `syncs.App.Mechanisms`, and list it in the `Uses` of each concept that imports it. `concepttest.Independent` fails when a mechanism imports a concept or another mechanism, or when `Uses` doesn't match a concept's imports. Mechanisms appear only in the developer guide, and synchronizations never name them. `mechanisms/speech` is the example.

Every spec embeds its journal (`//go:embed JOURNAL.md` into `Journal`), which the developer guide shows.

## 3. Compose it in syncs/

1. Add the Spec to `syncs.App.Include` in dependence order: after every concept it depends on. The guide uses this order.
2. Add synchronizations:

```go
concept.On(bookmark.Remove,
	"Removing a bookmark also throws away its article text and narration.",
	forgetRemoved, reader.Forget, narration.Forget),
concept.OnQueued(bookmark.Save,
	"When you save a link, the app fetches the article so you can read it here.",
	queueFetch, reader.Extract),
```

- `When` is the triggering action and the handler's event type must come from that action's package (checked).
- `Then` lists the actions the handler calls. This is not checked against the handler body, so keep them in step by hand.
- Use `OnQueued` for anything slow or external (HTTP fetches); the job struct and its `Handle` live in `syncs/`.
- Extend an existing sync's handler rather than adding a second sync on the same event when the sentence reads as one rule.

`listeners.All` is `syncs.App.Listeners()`; never register a concept listener by hand.

## 4. Mapping: handlers and pages

Handlers are the mapping from gestures to actions. A handler checks ownership (scope by `models.CurrentUser(r).ID`, 404 for other users), reads what it needs from one concept, and calls one action on another. Follow the resource rules: a new gesture gets its own handler package (`handlers/narrations` with `Store`/`Destroy`), not a custom verb.

Every listed action needs a gesture in the UI or a synchronization that calls it. An action with neither is a gap; Forget on Narration shipped without a button once.

The frontend has the same three layers as the backend, and `npm run check` enforces them with a lint rule in `vite.config.ts`:

- `resources/js/ui/`: generic widgets (`Button`) that know nothing about any concept. When two concepts need the same widget, move it here and make it generic rather than duplicating it.
- `resources/js/concepts/<key>/`: one folder per concept, named by its `Spec.Key()`, holding the components that show its state and perform its actions, plus its prop types. They import only their own folder (`./`) and `@/ui/`. They are pure: data in, callbacks out, never `@inertiajs/react`, so they can be shown anywhere, including the guide.
- `resources/js/pages/`: the composition, like `syncs/`. A page fetches nothing itself beyond its props, calls the server (`router.post`), and connects concepts. When one concept's component needs to show another's, give it `children` or a callback and let the page fill it: the narration player reports which segment it's speaking, and the page uses Reader view's `paragraphsOf` to highlight that paragraph.

Each concept folder has a `gestures.tsx` mapping its action names (lowercase, as `laravel concepts` prints them) to a function that draws the control for that action from the guide's example, declared `satisfies Gestures<'key'>` and registered in `resources/js/concepts/index.ts`. The types make it a compile error to miss a gesture for an action no synchronization performs, to name an action the spec doesn't have, or to leave a concept out of the registry. The guide shows the gestures, inert, next to each action's summary.

Types the frontend receives are generated, never written by hand. Each page's props are a Go struct with a `Component()` method, rendered with `inertia.RenderPage`; `laravel types` (run by `npm run build`) uses tygorgen to write `resources/js/types/generated.ts` from those structs, plus each concept's actions from the specs. A test fails when the file is stale. When you add a page, add its struct to `commands/types.go`, and give enum-like strings a named Go type with constants so they become unions. Concept folders may import `@/types/generated`.

Each concept with state the guide shows has an `Example` value next to its `Spec`, all describing the same item (ID 1). The guide handler sends them as one `example` prop, so the guide's controls show real data. Reader view has no gestures, because its actions run through synchronizations. A concept whose actions run on the device keeps that code in its folder too (`concepts/download/device.ts` talks to the service worker); its view components stay pure. `resources/js/components/` holds only page wiring that belongs to no concept, such as `RefreshWhileFetching`.

## 5. Tests

- `concepts/<name>/<name>_test.go` has `TestPrinciples`, calling `concepttest.Principles(t, Spec, map[string]func(*testing.T){...})` with one scenario per principle ID. Missing or extra scenarios fail. Each scenario runs the principle's story through the actions and asserts what the user would observe.
- Listeners are app-wide, so a concept's own tests also trigger its syncs. Fake external calls (`httpclienttest.New(client)`) even when the concept itself doesn't make them, and swap service clients via `services.From(client.Context())`.
- Device-action concepts test the server's half of each principle (what the device is told); check the device half in a browser.
- `syncs/syncs_test.go` already runs `concepttest.Composed` (well-formed specs, syncs name real actions, events come from the `When` concept) and `concepttest.Independent`. Add an end-to-end test there for each new synchronization.
- HTTP behaviour (auth, 404 for other users, validation) goes in `tests/feature/`.

## 6. Verify

```sh
gofmt -l . ; go vet ./... ; go test ./...
bash -lc 'laravel migrate'
bash -lc 'laravel concepts'   # read the new concept and syncs as a user would
```

Then open `/guide` and check the new section reads well, and exercise the feature in a browser.

## 7. Journal the decisions

Each concept has a design journal at `concepts/<name>/JOURNAL.md`; decisions about how concepts connect go in `syncs/JOURNAL.md`. Jackson's reason: insight that lives only in code gets erased by the next programmer who doesn't know why it's there. The `Spec` says what a concept is now; the journal says why, and what was rejected.

Add a dated entry (`## YYYY-MM-DD: Decision in a few words`) whenever a decision changes a purpose, principle, action or synchronization, a user-reported problem changes the design, or you deliberately leave something out. Write what was decided, why, and the alternative it beat, in a short paragraph or two. Append; don't rewrite old entries. When a later decision reverses one, add a new entry that says so.

Don't journal implementation detail that the code or tests already make obvious.
