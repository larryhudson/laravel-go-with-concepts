import { useEffect, useState } from 'react';

// Download's actions run on the device, in the service worker
// (public/sw.js). This hook is how a page asks it to save or remove the
// offline copy, and hears what it holds.

export interface OfflineList {
    supported: boolean;
    online: boolean;
    // Null until the service worker answers.
    status: Status | null;
    // Bytes this device's copy uses, if the browser says.
    used: number | null;
    save: () => void;
    remove: () => void;
}

export interface Status {
    on: boolean;
    saving: boolean;
    articles: number;
    recordings: number;
}

function tell(action: 'save' | 'remove' | 'status') {
    void navigator.serviceWorker.ready.then((registration) => registration.active?.postMessage(action));
}

export function useOfflineList(): OfflineList {
    const supported = typeof navigator !== 'undefined' && 'serviceWorker' in navigator && window.isSecureContext;
    const [online, setOnline] = useState(true);
    const [status, setStatus] = useState<Status | null>(null);
    const [used, setUsed] = useState<number | null>(null);

    useEffect(() => {
        if (!supported) return;

        const onMessage = (event: MessageEvent) => {
            if (event.data?.type !== 'download') return;
            setStatus(event.data as Status);
            void navigator.storage?.estimate().then((estimate) => setUsed(estimate.usage ?? null));
        };
        const onConnection = () => setOnline(navigator.onLine);

        setOnline(navigator.onLine);
        navigator.serviceWorker.addEventListener('message', onMessage);
        window.addEventListener('online', onConnection);
        window.addEventListener('offline', onConnection);
        tell('status');

        return () => {
            navigator.serviceWorker.removeEventListener('message', onMessage);
            window.removeEventListener('online', onConnection);
            window.removeEventListener('offline', onConnection);
        };
    }, [supported]);

    return { supported, online, status, used, save: () => tell('save'), remove: () => tell('remove') };
}
