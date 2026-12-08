// The Download concept's state and actions (concepts/download). Once you
// save your list offline, this keeps a copy of every article the server
// lists at /downloads, with its finished narration, and serves them when
// the network is gone. The list is saved while the OFFLINE cache exists.

const ASSETS = 'assets-v1';
const OFFLINE = 'offline-v1';

self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
    event.waitUntil(
        (async () => {
            for (const name of await caches.keys()) {
                if (name !== ASSETS && name !== OFFLINE) await caches.delete(name);
            }
            await self.clients.claim();
        })(),
    );
});

self.addEventListener('message', (event) => {
    const actions = { save, remove, sync, status: announce };
    if (actions[event.data]) event.waitUntil(actions[event.data]());
});

async function save() {
    await caches.open(OFFLINE);
    await sync();
}

async function remove() {
    await running;
    await caches.delete(OFFLINE);
    await caches.delete(ASSETS);
    await announce();
}

self.addEventListener('fetch', (event) => {
    const request = event.request;
    const url = new URL(request.url);
    if (request.method !== 'GET') return;

    if (url.origin !== location.origin) {
        if (url.pathname.startsWith('/media/')) event.respondWith(audio(request));
        return;
    }
    if (url.pathname.startsWith('/build/')) {
        event.respondWith(asset(request));
        return;
    }
    if (request.mode === 'navigate') {
        event.respondWith(networkFirst(request, (html) => html));
        return;
    }
    if (request.headers.get('X-Inertia')) {
        event.respondWith(networkFirst(request, inertiaJSON));
    }
});

// Sync makes this device's copy match the server's list. Only one runs at a
// time; a sync asked for while one runs makes it go round once more, since
// the list may have changed after it was read...
let running = null;
let again = false;

async function sync() {
    if (!(await caches.has(OFFLINE))) return announce();
    if (running) {
        again = true;
        return running;
    }

    running = (async () => {
        await announce({ saving: true });
        do {
            again = false;
            await reconcile();
        } while (again);
    })().finally(async () => {
        running = null;
        await announce();
    });

    return running;
}

async function reconcile() {
    let response;
    try {
        response = await fetch('/downloads', { headers: { Accept: 'application/json' }, cache: 'no-store' });
    } catch {
        return;
    }
    if (response.status === 401 || response.status === 403) {
        await caches.delete(OFFLINE);
        return;
    }
    if (!response.ok) return;

    const { downloads } = await response.json();
    const cache = await caches.open(OFFLINE);
    const wanted = new Set();

    for (const page of ['/', ...downloads.map((d) => d.page)]) {
        wanted.add(new URL(page, location.origin).href);
        await storePage(cache, page);
    }
    for (const { audio: url } of downloads) {
        if (!url) continue;
        wanted.add(url);
        if (await cache.match(url)) continue;
        try {
            const file = await fetch(url, { mode: 'cors' });
            if (file.ok && file.status === 200) await cache.put(url, file);
        } catch {
            wanted.delete(url);
        }
    }

    for (const request of await cache.keys()) {
        if (!wanted.has(request.url)) await cache.delete(request);
    }
}

async function storePage(cache, page) {
    try {
        const response = await fetch(page, { headers: { Accept: 'text/html' }, cache: 'no-store' });
        if (!response.ok || response.redirected) return;

        const html = await response.clone().text();
        await cache.put(page, response);

        const assets = await caches.open(ASSETS);
        for (const [, path] of html.matchAll(/(?:src|href)="(\/build\/[^"]+)"/g)) {
            if (!(await assets.match(path))) await assets.add(path);
        }
    } catch {
        // Offline part way through: keep what's already stored.
    }
}

// Announce tells open pages whether the list is saved, and what this device
// holds, counted from the cache itself...
async function announce(extra = {}) {
    const on = await caches.has(OFFLINE);
    const keys = on ? await (await caches.open(OFFLINE)).keys() : [];
    const message = {
        type: 'download',
        on,
        saving: false,
        articles: keys.filter((r) => new URL(r.url).pathname.startsWith('/bookmarks/')).length,
        recordings: keys.filter((r) => new URL(r.url).pathname.startsWith('/media/')).length,
        ...extra,
    };
    for (const client of await self.clients.matchAll()) client.postMessage(message);
}

// Built assets have content hashes in their names, so a cached copy is
// never stale...
async function asset(request) {
    const cached = await caches.match(request, { cacheName: ASSETS });
    if (cached) return cached;

    const response = await fetch(request);
    if (response.ok && (await caches.has(OFFLINE))) (await caches.open(ASSETS)).put(request, response.clone());

    return response;
}

// A gateway error means Tailscale is up but the app isn't, which for the
// reader is the same as being offline...
async function networkFirst(request, fromHTML) {
    let response;
    try {
        response = await fetch(request);
        if (response.status < 502 || response.status > 504) return response;
    } catch {
        response = null;
    }

    const cached = await caches.match(new URL(request.url).pathname, { cacheName: OFFLINE });
    if (cached) return fromHTML(cached);

    if (request.mode === 'navigate') return offlinePage();

    return response ?? Response.error();
}

// Inertia visits ask for the page as JSON. Offline, the cached HTML already
// holds that JSON in its data-page script...
async function inertiaJSON(cached) {
    const html = await cached.text();
    const match = html.match(/<script data-page="app" type="application\/json">([\s\S]*?)<\/script>/);

    return new Response(match[1], {
        headers: { 'Content-Type': 'application/json', 'X-Inertia': 'true', Vary: 'X-Inertia' },
    });
}

function offlinePage() {
    return new Response(
        '<!doctype html><meta name="viewport" content="width=device-width"><title>Offline</title>' +
            '<p style="font-family:sans-serif;padding:2rem">The app can\'t be reached, and this page isn\'t saved on this device. <a href="/">Your list</a></p>',
        { headers: { 'Content-Type': 'text/html' } },
    );
}

// The audio element seeks with Range requests, so a stored recording has to
// answer them with the bytes asked for...
async function audio(request) {
    const cached = await caches.match(request.url, { cacheName: OFFLINE });
    if (!cached) return fetch(request);

    const blob = await cached.blob();
    const type = cached.headers.get('Content-Type') || 'audio/mp4';
    const range = /bytes=(\d*)-(\d*)/.exec(request.headers.get('Range') || '');
    if (!range) {
        return new Response(blob, {
            headers: { 'Content-Type': type, 'Content-Length': String(blob.size), 'Accept-Ranges': 'bytes' },
        });
    }

    let start = range[1] ? Number(range[1]) : blob.size - Number(range[2]);
    let end = range[1] && range[2] ? Number(range[2]) : blob.size - 1;
    start = Math.max(0, start);
    end = Math.min(end, blob.size - 1);
    if (start > end) {
        return new Response(null, { status: 416, headers: { 'Content-Range': `bytes */${blob.size}` } });
    }

    return new Response(blob.slice(start, end + 1), {
        status: 206,
        headers: {
            'Content-Type': type,
            'Content-Length': String(end - start + 1),
            'Content-Range': `bytes ${start}-${end}/${blob.size}`,
            'Accept-Ranges': 'bytes',
        },
    });
}
