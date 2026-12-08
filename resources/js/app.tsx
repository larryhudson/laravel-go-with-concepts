import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});

// Download's state and actions live in public/sw.js. Once the list is saved
// offline, it catches up on load, when the connection comes back, and after
// visits that may have changed the list; until then these syncs do nothing.
if ('serviceWorker' in navigator && window.isSecureContext) {
    void navigator.serviceWorker.register('/sw.js');
    void navigator.storage?.persist?.();

    let last = 0;
    const sync = () => {
        last = Date.now();
        void navigator.serviceWorker.ready.then((registration) => registration.active?.postMessage('sync'));
    };

    sync();
    window.addEventListener('online', sync);
    router.on('success', (event) => {
        if (event.detail.page.url === '/' || Date.now() - last > 30_000) sync();
    });
}
