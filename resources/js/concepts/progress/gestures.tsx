import type { Gestures } from '@/types/generated';
import { MarkButton, ProgressSummary } from './Progress';

// Track happens as you scroll, so the guide shows what it records.
export const gestures = {
    track: ({ progress }) => <ProgressSummary percent={progress.percent} />,
    finish: () => <MarkButton />,
    forget: () => <MarkButton finished />,
} satisfies Gestures<'progress'>;
