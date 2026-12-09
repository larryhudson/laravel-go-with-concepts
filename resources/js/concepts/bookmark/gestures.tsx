import type { Gestures } from '@/types/generated';
import { RemoveBookmarkButton, SaveLinkForm } from './Bookmark';

export const gestures = {
    save: () => <SaveLinkForm />,
    remove: () => <RemoveBookmarkButton />,
} satisfies Gestures<'bookmark'>;
