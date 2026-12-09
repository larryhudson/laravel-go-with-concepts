# Reading progress: design journal

Why Reading progress is designed the way it is. The `Spec` in `progress.go` says what the concept is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes the purpose, principles, actions or synchronizations.

## 2026-12-09: Kindle's place and Instapaper's progress, as one concept

Reading progress is the concept behind Kindle's "furthest page read" and Instapaper's and Pocket's progress bars: "Pick up each article where you left off, and see how far through it you are." We considered splitting it into a place (where to resume) and a read/unread status. Both parts serve the same person with the same mission (knowing where you are in your reading), and no scenario wants one without the other, so they pass Jackson's coherence tests as one purpose. Unread, In progress and Finished are three views of the same state, not a separate Archive (see `concepts/bookmark/JOURNAL.md`).

## 2026-12-09: Automatic, like every ebook reader

The place is remembered as you scroll, and reaching the end marks the article finished, with no button needed. This breaks the skill's default of the less automatic option on purpose: Larry asked for an ebook reader's behaviour, and every reader app saves your place without asking. Mark as finished and Mark as unread stay as buttons, so the automation is a default, not the only way.

Only your own scrolling (touch, wheel, keys) moves the place. The jump back to your place, and the page reflowing as fonts and images load, don't count. Without this, opening an article on a second device saved wherever the reflow left it and overwrote the place from the first device.

## 2026-12-09: A place is a paragraph and a fraction of it, per account

The place is stored on the server, per account, so it follows you between phone and desktop. Pixel offsets don't survive a different screen width, so the place is a paragraph number, counted as Reader view counts paragraphs, plus how far into that paragraph you are, in thousandths. The fraction is needed because some pages, such as Paul Graham's essays, are one paragraph split by line breaks. With the paragraph alone, every place in those essays was paragraph 0. Across widths this lands within a line or two.

## 2026-12-09: Finished is sticky, and a finished article reopens at its end

Scrolling back up in a finished article still saves your place but doesn't make it unread; only Mark as unread does, which forgets the place and goes back to the top. A finished article reopens where you left it, as Kindle does.

## 2026-12-09: Left out for now

- Listening doesn't move your place. Narration reports which paragraph is playing, so a `narration` → `progress.Track` synchronization is possible, but Narration has no action for "listened up to here" yet, and moving the page under someone who is also reading would take control from them.
- Offline reading doesn't save your place. The device's copy of a page has the place from when it was saved, and places saved while offline are dropped rather than queued.
