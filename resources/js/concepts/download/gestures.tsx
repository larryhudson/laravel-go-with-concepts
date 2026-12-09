import type { Gestures } from '@/types/generated';
import { RemoveOfflineButton, SaveOfflineButton } from './SaveOffline';

export const gestures = {
    save: () => <SaveOfflineButton />,
    remove: () => <RemoveOfflineButton />,
} satisfies Gestures<'download'>;
