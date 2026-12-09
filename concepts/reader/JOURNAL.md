# Reader view: design journal

Why Reader view is designed the way it is. The `Spec` in `reader.go` says what the concept is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes the purpose, principles, actions or synchronizations.

## 2026-12-08: Named after Safari's and Firefox's Reader

Fetching a page and stripping it to its article is the concept browsers call Reader view, so we use that name and purpose ("Read a page's text without the clutter") rather than inventing "extraction". Extraction uses go-readability, and the result is sanitized with bluemonday before it is stored or shown.

## 2026-12-08: A page that can't be read is a state, not an error

Some pages can't be fetched or have no article in them. Instead of hiding these, the article is stored with status `failed`, and opening it says so and links to the original. That is the `unreadable` principle, so the failure case is part of the design rather than a bug path.

## 2026-12-08: Paragraphs are a shared contract with the player

`Paragraphs(content)` splits the stored article into its innermost text blocks. Narration is sent exactly these paragraphs, and the player highlights the one being spoken by finding the same blocks in the page with `paragraphSelector` in `NarrationPlayer.tsx`. The two lists must stay in step: if one changes, the highlighting drifts.

Reader view still knows nothing about Narration. The Listen handler reads paragraphs here and passes plain text to Narration.

## 2026-12-09: Reading progress counts the same paragraphs

Reading progress stores your place as a paragraph number in the same numbering, so the paragraph contract now has three users. The browser half moved from `NarrationPlayer.tsx` to `resources/js/paragraphs.ts`, which the player and the reading-progress component share; keep it in step with `blocks` in `reader.go`.
