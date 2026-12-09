import type { Gestures } from '@/types/generated';
import { ListenButton, RemoveNarrationButton } from './Narration';

export const gestures = {
    narrate: () => <ListenButton />,
    forget: () => <RemoveNarrationButton />,
} satisfies Gestures<'narration'>;
