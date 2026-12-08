import { useEffect, useState } from 'react';

// The buttons for the Download concept, whose actions run in the service
// worker (public/sw.js).

interface Status {
    on: boolean;
    saving: boolean;
    articles: number;
    recordings: number;
}

function tell(action: 'save' | 'remove' | 'status') {
    void navigator.serviceWorker.ready.then((registration) => registration.active?.postMessage(action));
}

function plural(count: number, word: string) {
    return `${count} ${word}${count === 1 ? '' : 's'}`;
}

export default function SaveOffline() {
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

    if (!supported) {
        return <p className="mb-4 text-sm text-stone-500">Saving your list offline needs the app's HTTPS address.</p>;
    }
    if (!status) return null;

    return (
        <div className="mb-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
            {!online && (
                <p className="w-full rounded-md bg-amber-100 px-3 py-2 text-amber-900">
                    {status.on
                        ? "You're offline. Your saved articles still open, and finished narrations still play."
                        : "You're offline, and your list isn't saved on this device."}
                </p>
            )}
            {status.saving && <span className="text-stone-500">Saving offline…</span>}
            {!status.saving && status.on && (
                <span className="text-stone-600">
                    ✓ Saved offline: {plural(status.articles, 'article')}, {plural(status.recordings, 'narration')}
                    {used !== null && ` · ${Math.max(1, Math.round(used / 1_000_000))} MB`}
                </span>
            )}
            {!status.on && online && (
                <button
                    onClick={() => tell('save')}
                    className="rounded-md border border-stone-300 bg-white px-3 py-1.5 hover:bg-stone-100"
                >
                    ⤓ Save offline
                </button>
            )}
            {status.on && !status.saving && (
                <button onClick={() => tell('remove')} className="text-stone-500 hover:text-red-700">
                    Remove offline copy
                </button>
            )}
        </div>
    );
}
