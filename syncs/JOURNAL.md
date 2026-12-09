# Composition: design journal

Why the app includes the concepts it does and synchronizes them as it does. `syncs.go` says what the composition is now; this records the decisions behind it, oldest first. Decisions about a single concept go in that concept's own `JOURNAL.md`.

## 2026-12-08: Save fetches the article

`bookmark.Save → reader.Extract`, queued. Saving a link without its article would leave the reader with nothing to read, and fetching is slow and external, so it runs as a queued job (`FetchSavedPage`) rather than inside the save. This is Jackson's collaborative composition: automation the user always wants.

## 2026-12-08: Remove forgets everything about the item

`bookmark.Remove → reader.Forget, narration.Forget`. Without it, an article's text and recording would outlive its bookmark, the bookkeeping kind of free composition from Jackson's todo and label example. When a new concept keeps state per item, add its forget action to this synchronization.

## 2026-12-08: What we chose not to synchronize

- Save doesn't start a narration (see `concepts/narration/JOURNAL.md`). An opt-in "Narrate new saves" setting may add it later.
- Download has no synchronizations; it reads `/downloads` instead (see `concepts/download/JOURNAL.md`).
- Finishing an article won't archive or hide it. There is no Archive concept (see `concepts/bookmark/JOURNAL.md`).

## 2026-12-08: Dependence order

Bookmark, then Reader view, then Narration and Download. Reading progress and Highlight are planned next, both after Reader view. `Include` follows this order, so the guide never explains a concept before the ones it relies on.

## 2026-12-09: Reading progress joins the composition

Reading progress comes after Reader view in `Include`, since its places count Reader view's paragraphs, and before Narration and Download. `bookmark.Remove` now also calls `progress.Forget`, so a place doesn't outlive its bookmark. No other synchronizations: Save doesn't create a place (no place means unread), and listening to a narration doesn't move it yet (see `concepts/progress/JOURNAL.md`). The list's Unread, In progress and Finished tabs come from the handler reading Reading progress next to Bookmark, the synergy `concepts/bookmark/JOURNAL.md` planned in place of an Archive.

## 2026-12-09: Pages are the frontend's composition

The frontend now mirrors the backend so the two can't drift apart. Each concept's components live in `resources/js/concepts/<key>/` and import only their own folder and the generic `resources/js/ui/` layer; pages connect them, as this package connects concepts in Go. Larry's concern was that concept folders would lead either to duplicated widgets or to concepts importing each other; the `ui/` layer takes the shared widgets, and pages take the connections. Concept components are pure (no Inertia), which is also what lets the guide show each action's real button. A lint rule in `vite.config.ts` enforces the imports. Every concept now has its folder. Download's service-worker messaging lives in its folder as a hook, because those are Download's own actions running on the device, while its buttons stay pure. Reading progress no longer saves places itself: it reports them, and the page sends them. A check that every action has a gesture or a sync is still to come.

## 2026-12-09: The frontend's types come from Go

Hand-written TypeScript types drifted from the Go structs they described, so page props are now Go structs rendered with `inertia.RenderPage`, and `laravel types` generates `resources/js/types/generated.ts` from them. We used tygorgen rather than writing a generator: tygo turns pointers into optional fields and types from other packages into `any`, while tygorgen gives `T | null` and follows types across packages. Our command adds each concept's actions from the specs, which makes gestures type-checked: the missing Forget button would now fail the build. Each concept also has an `Example` for the same item, which the guide uses so every concept's controls describe one saved link.

## 2026-12-09: Mechanisms, and two guides

As the app grows, the user guide should stay short while the code behind it stays clear. Jackson calls behind-the-scenes machinery internal mechanisms and warns against exposing them to users; we give them the same structure as concepts instead of leaving them unstructured. A mechanism is a concept whose users are other code, in `mechanisms/`, with a spec, tested principles and a journal. Speech (formerly `tts/`) is the first. The user guide now shows each concept's purpose and main principle, with actions and other principles behind "More". A developer guide at `/guide/internals`, open only to users with the developer flag (404 for others), shows concepts and mechanisms in full, every synchronization, and each journal: the concept handbook Jackson recommends, generated so it can't go stale. We chose a per-user flag over showing it only in development so Larry can read it on the deployed app.
