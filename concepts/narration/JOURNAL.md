# Narration: design journal

Why Narration is designed the way it is. The `Spec` in `narration.go` says what the concept is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes the purpose, principles, actions or synchronizations.

## 2026-12-08: Listen, from Pocket, Instapaper and Matter

Narration is the familiar Listen button, with its own purpose ("Listen to an article instead of reading it"), so it is a concept of its own rather than a feature of Reader view. The hard parts (one job at a time, caching by text and voice, streaming while generating, deduplicating identical requests) already live in a separate text-to-speech service on the same tailnet, so the concept's state is small: which recording belongs to which item.

## 2026-12-08: Through the Go backend, audio straight from the service

Narration is a Go concept, not something the browser does with the TTS service on its own, so it appears in the guide, takes part in synchronizations and is cleaned up when a bookmark is removed. The service token stays on the server (`TTS_TOKEN` in `.env`). The browser plays signed audio links from the service's tailnet address (`TTS_PUBLIC_URL`), which needs no proxy because the app is only reachable over the tailnet anyway.

## 2026-12-08: Send paragraphs, not HTML

`Narrate` takes a title and paragraphs as plain text, one segment per paragraph. The service reports when each paragraph starts, which lets the player highlight the paragraph being spoken, and later could let listening move Reading progress forward. Taking plain text also keeps Narration from depending on Reader view.

## 2026-12-08: hls.js plays from the start

Chrome and Safari can play the growing stream natively, but they treat it as a live broadcast and jump to the newest audio each time a chunk finishes. Larry hit this when testing. The player now uses hls.js with `startPosition: 0` and `maxLiveSyncPlaybackRate: 1`, so it plays the whole recording in order while it is still being made. The native player is only a fallback.

## 2026-12-08: Forget is a button too, and stops work in progress

Forget first shipped with only a synchronization (on bookmark removal) and no gesture, so a finished recording couldn't be dropped by hand. It now has a Remove narration button. Forget also cancels the service job if it is still generating, so a forgotten recording stops using the CPU; a failed cancel is logged, not fatal, because the row must still go.

## 2026-12-08: Never narrate automatically, for now

Saving a link doesn't start a narration, and neither does saving the list offline. The service makes one recording at a time and accepts at most four jobs, so narrating every save would fill its queue and take control from the user: Jackson's over-synchronization. A "Narrate new saves" setting may come later as an opt-in `bookmark.Save → narration.Narrate` synchronization, so narrations are ready by the time a phone downloads the list.

Voice is the service default (Toby). A voice choice can be a setting later.

## 2026-12-09: The title is segment "title", paragraphs keep their numbers

Narration used to send the title as segment "0", so segment n was paragraph n-1 and the player had to know about the offset. Now the title is segment "title" and paragraph n is segment "n", the same number Reader view gives it, so a timing's ID is the paragraph number.

The service keeps each recording's timings with the IDs it was sent, and its cache key includes the IDs, so recordings made before this keep the old numbering for as long as the service keeps them. `Find` renumbers their timings as it reads them: the title is always spoken first, so a recording with timings but none for "title" is an older one. This avoids a column recording which numbering each row uses. It can go once no older recording is left in the service's cache.
