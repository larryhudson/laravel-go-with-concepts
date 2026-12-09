import Button from '@/ui/Button';
import ProgressBar from '@/ui/ProgressBar';
import type { Progress } from '@/types/generated';

// Reading progress's state in the list: the tabs it sorts bookmarks into,
// and how far through each one you are.

export const progressTabs = {
    all: 'All',
    unread: 'Unread',
    reading: 'In progress',
    finished: 'Finished',
};

export type ProgressTab = keyof typeof progressTabs;

export const emptyTab: Record<ProgressTab, string> = {
    all: 'Nothing saved yet. Paste a link above to start your list.',
    unread: 'Nothing unread.',
    reading: 'Nothing in progress.',
    finished: 'Nothing finished yet.',
};

export function tabOf(progress: Progress | null): Exclude<ProgressTab, 'all'> {
    if (progress?.finishedAt) return 'finished';

    return progress ? 'reading' : 'unread';
}

export function ProgressSummary({ percent, finished = false }: { percent: number; finished?: boolean }) {
    return (
        <span className="mt-1 flex items-center gap-2 text-xs text-stone-500">
            <ProgressBar percent={finished ? 100 : percent} />
            {finished ? 'Finished' : `${percent}% read`}
        </span>
    );
}

// Mark as finished, or Mark as unread once it's finished.
export function MarkButton({ finished = false, onMark }: { finished?: boolean; onMark?: () => void }) {
    return (
        <Button look="link" onClick={onMark}>
            {finished ? 'Mark as unread' : 'Mark as finished'}
        </Button>
    );
}
