import { ListenButton, RemoveNarrationButton } from './Narration';

// How each of Narration's actions looks in the app, keyed by the action's
// name in the Go spec. The guide shows these next to each action.
export const gestures = {
    narrate: <ListenButton />,
    forget: <RemoveNarrationButton />,
};
