# Speech: design journal

Why the Speech mechanism is designed the way it is. The `Spec` in `speech.go` says what it is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes its purpose, principles or actions.

## 2026-12-08: A client for a service we already run

Speech is a thin client for the text-to-speech service that NetNewsWire already uses on the tailnet. The service does the hard parts: one job at a time, caching by text and voice, streaming HLS while it generates, and reusing the job when the same request arrives twice. The app holds only the job ID, in Narration's state.

## 2026-12-08: Two addresses, one token

`TTS_URL` is where the server reaches the service and `TTS_PUBLIC_URL` is where browsers fetch audio. Audio links are signed, so the token stays on the server. `Generate` always asks the service to retry a failed attempt, because a caller asking again always wants a fresh try.

## 2026-12-09: A mechanism, not a concept

Speech has no user-facing purpose: people listen to a Narration, and Speech is how Narration gets its audio. It moved from `tts/` to `mechanisms/speech/` and gained a spec with a developer-facing purpose and tested principles, so it has the same discipline as a concept without appearing in the user guide. Mechanisms never import concepts or each other, and synchronizations never name them.
