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
