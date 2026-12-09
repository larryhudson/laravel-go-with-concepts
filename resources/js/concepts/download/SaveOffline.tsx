import Button from '@/ui/Button';
import type { OfflineList } from './device';

// Download's gestures and state on the list page.

function plural(count: number, word: string) {
    return `${count} ${word}${count === 1 ? '' : 's'}`;
}

export function SaveOfflineButton({ onSave }: { onSave?: () => void }) {
    return (
        <Button className="px-3 py-1.5" onClick={onSave}>
            ⤓ Save offline
        </Button>
    );
}

export function RemoveOfflineButton({ onRemove }: { onRemove?: () => void }) {
    return (
        <Button look="quiet" onClick={onRemove}>
            Remove offline copy
        </Button>
    );
}

export default function SaveOffline({ supported, online, status, used, save, remove }: OfflineList) {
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
            {!status.on && online && <SaveOfflineButton onSave={save} />}
            {status.on && !status.saving && <RemoveOfflineButton onRemove={remove} />}
        </div>
    );
}
