# Read later, built with concepts

A small read-later app (in the spirit of Instapaper) built with [Laravel for Go](https://laravel.com/go), Inertia, React and Tailwind. You save links, read them in a clean reader view, listen to them as narrated audio, and save your list offline as a PWA.

It is also an experiment in designing software with Daniel Jackson's *concepts*, from [The Essence of Software](https://essenceofsoftware.com). Every user-facing feature is a freestanding concept with a name, purpose, state, actions and operational principles, declared in Go next to the code that implements it. Concepts never import each other; synchronizations in `syncs/` connect them. The in-app guide (`/guide`) and `laravel concepts` are generated from those declarations, and tests fail if an operational principle has no scenario or a concept imports another.

## Concepts

| Concept | Purpose |
| --- | --- |
| Bookmark | Keep links you want to come back to. |
| Reader view | Read a page's text without the clutter. |
| Narration | Listen to an article instead of reading it. |
| Download | Read and listen without a connection. |

Each concept lives in `concepts/<name>/`, with a `JOURNAL.md` recording why it is designed the way it is. `AGENTS.md` and the `building-concepts` skill in `.agents/skills/` describe how to add one.

## Running it

You need Go, Node and PostgreSQL.

```sh
cp .env.example .env      # set DATABASE_URL, and the TTS_* variables for narration
npm install && npm run build
go run . key:generate
go run . migrate
go run . serve            # in one terminal
go run . queue:work       # in another, to fetch saved pages
```

Narration needs a separate text-to-speech service: the app posts an article's paragraphs to `TTS_URL` and plays back the HLS stream it returns. Without one, everything except Listen works. Offline saving needs the app served over HTTPS.

```sh
go test ./...
go run . concepts         # print the app's concepts and synchronizations
```

## License

MIT
