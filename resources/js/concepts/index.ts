import type { concepts, Gestures } from '@/types/generated';
import { gestures as bookmark } from './bookmark/gestures';
import { gestures as download } from './download/gestures';
import { gestures as narration } from './narration/gestures';
import { gestures as progress } from './progress/gestures';

// Every concept's gestures, keyed as the Go specs name concepts and actions.
// The type requires an entry for every concept in the app, and a gesture for
// every action that no synchronization performs. Reader view's actions all
// run through synchronizations, so it needs none.
export const gestures: { [K in keyof typeof concepts]: Gestures<K> } = {
    bookmark,
    reader: {},
    progress,
    narration,
    download,
};
