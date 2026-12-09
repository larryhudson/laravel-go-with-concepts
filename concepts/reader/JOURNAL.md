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

## 2026-12-09: Reader view numbers the paragraphs

The paragraph rule lived in two copies that had to be kept in step by hand: `blocks` here and a selector in `resources/js/paragraphs.ts`. If they drifted, the narration highlight and the saved reading place pointed at the wrong paragraph and nothing failed. Now this concept is the only place that decides what a paragraph is. Paragraphs are part of Reader view's state, numbered from 0 in reading order, and other concepts refer to one by its number, as they refer to a bookmark by its ID. We didn't make Paragraph a concept of its own: it has no purpose a user would recognise apart from reading the article.

The content `Find` and `ForItems` return marks each paragraph with `data-paragraph="n"`, and the reader page finds paragraphs only by that attribute. The numbering happens when the article is read, not when it's extracted, so articles saved before this get numbers without a backfill, and a change to the rule renumbers every article at once. A test checks that the numbered blocks are exactly `Paragraphs()` for the same content.
