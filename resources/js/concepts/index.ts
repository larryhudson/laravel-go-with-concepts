import type { ReactNode } from 'react';
import { gestures as bookmark } from './bookmark/gestures';
import { gestures as download } from './download/gestures';
import { gestures as narration } from './narration/gestures';
import { gestures as progress } from './progress/gestures';

// Every concept's gestures, keyed by the concept's key and then the action's
// name, as the Go specs name them. Reader view has none: its actions run
// through synchronizations.
export const gestures: Record<string, Record<string, ReactNode>> = { bookmark, progress, narration, download };
