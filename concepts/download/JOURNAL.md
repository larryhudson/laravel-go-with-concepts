# Download: design journal

Why Download is designed the way it is. The `Spec` in `download.go` says what the concept is now; this records the decisions behind it, oldest first. Add an entry whenever a decision changes the purpose, principles, actions or synchronizations.

## 2026-12-08: Spotify's downloaded playlist, for the whole list

Download is the concept behind Spotify's and Netflix's downloads: "Read and listen without a connection." We considered per-article downloads and automatic caching of everything. Larry chose a Save offline button that saves the whole list, per device. Automatic caching would take the choice (and phone storage) away from the user; a per-article button can come later.

## 2026-12-08: Once saved, a device keeps itself current

After Save offline, the device stays on and catches up with new links, removed links and finished narrations whenever the app is open and online (the `current` principle), until Remove offline copy turns it off. The alternative, a one-off snapshot the user refreshes by hand, would leave stale copies and is the kind of under-synchronization Jackson warns about.

## 2026-12-08: Device actions

Save and remove run in the service worker (`public/sw.js`), so they are `Device` actions in the spec: shown in the guide and `laravel concepts`, but not callable from synchronizations or checked by the build. This was the one addition the concept framework needed. The server's half is `/downloads`, which lists what the device should hold; the principle tests check that list, and the device half was checked in a browser with the server stopped.

Download needs no synchronizations. Removing a bookmark drops it from `/downloads`, and the device deletes its copy on its next sync.

## 2026-12-08: Only finished audio, with range requests

The device stores a narration's finished `.m4a` file, never the growing stream, and only once it is ready; a narration that finishes later arrives on the next sync. Saving offline never starts a narration. The audio element seeks with byte-range requests, so the service worker answers them from the cached file. The list shows how much space the offline copy uses, since a long narration is about 25 MB.

## 2026-12-08: HTTPS and the offline signal

Service workers need a secure origin, so the app is served over HTTPS by Tailscale Serve. When the app can't be reached, the device serves its copy. That includes a 502 to 504 from Tailscale, not only a network error, because Tailscale answers on the app's behalf when the server is down.
