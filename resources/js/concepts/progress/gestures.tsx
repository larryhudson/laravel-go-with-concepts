import { MarkButton, ProgressSummary } from './Progress';

// Track happens as you scroll, so the guide shows what it records.
export const gestures = {
    track: <ProgressSummary percent={40} />,
    finish: <MarkButton />,
    forget: <MarkButton finished />,
};
