import { useState } from 'react';
import Button from '@/ui/Button';

// Bookmark's gestures and state: Save is the link form, Remove is the button
// on each bookmark in the list.

interface SaveProps {
    error?: string;
    busy?: boolean;
    // clear empties the form, for the page to call once the link is saved.
    onSave?: (url: string, clear: () => void) => void;
}

export function SaveLinkForm({ error, busy = false, onSave }: SaveProps) {
    const [url, setUrl] = useState('');

    return (
        <form
            className="mb-8 flex flex-col gap-2"
            onSubmit={(event) => {
                event.preventDefault();
                onSave?.(url, () => setUrl(''));
            }}
        >
            <div className="flex gap-2">
                <input
                    name="url"
                    type="url"
                    value={url}
                    onChange={(event) => setUrl(event.target.value)}
                    placeholder="Paste a link to read later"
                    className="grow rounded-md border border-stone-300 bg-white px-3 py-2"
                />
                <Button type="submit" look="solid" disabled={busy}>
                    Save
                </Button>
            </div>
            {error && <span className="text-sm text-red-700">{error}</span>}
        </form>
    );
}

export function RemoveBookmarkButton({ onRemove }: { onRemove?: () => void }) {
    return (
        <Button look="quiet" className="shrink-0" onClick={onRemove}>
            Remove
        </Button>
    );
}

interface RowProps {
    url: string;
    // What the link is called, if something knows better than its address.
    title?: string;
    href: string;
    onOpen?: () => void;
    onRemove?: () => void;
    // What other concepts show about the bookmark, under its title.
    children?: React.ReactNode;
}

// One bookmark in your list. A plain click calls onOpen; other clicks, such
// as opening in a new tab, follow the link as usual.
export function BookmarkRow({ url, title, href, onOpen, onRemove, children }: RowProps) {
    return (
        <li className="flex items-start justify-between gap-4 py-4">
            <a
                href={href}
                className="flex min-w-0 flex-col gap-1"
                onClick={(event) => {
                    if (!onOpen || event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
                    event.preventDefault();
                    onOpen();
                }}
            >
                <span className="font-serif text-xl">{title || url}</span>
                {children}
            </a>
            <RemoveBookmarkButton onRemove={onRemove} />
        </li>
    );
}

export function BookmarkList({ empty, children }: { empty: string; children: React.ReactNode[] }) {
    if (children.length === 0) return <p className="py-4 text-stone-600">{empty}</p>;

    return <ul className="flex flex-col divide-y divide-stone-200">{children}</ul>;
}
