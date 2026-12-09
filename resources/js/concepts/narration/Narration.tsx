import Button from '@/ui/Button';
import type { Recording } from '@/types/generated';

// Narration's gestures and state on a page. Narrate is the Listen button and
// Forget is Remove narration; the page decides what pressing them does.

export function ListenButton({ again = false, busy = false, onListen }: ListenProps) {
    return (
        <Button disabled={busy} onClick={onListen}>
            {busy ? 'Starting…' : again ? 'Try listening again' : '▶ Listen'}
        </Button>
    );
}

interface ListenProps {
    again?: boolean;
    busy?: boolean;
    onListen?: () => void;
}

export function RemoveNarrationButton({ generating = false, onRemove }: RemoveProps) {
    return (
        <Button look="quiet" onClick={onRemove}>
            {generating ? 'Stop and remove narration' : 'Remove narration'}
        </Button>
    );
}

interface RemoveProps {
    generating?: boolean;
    onRemove?: () => void;
}

interface Props {
    recording: Recording | null;
    busy: boolean;
    onListen: () => void;
    onRemove: () => void;
    // The player, which the page supplies so it can follow along in the text.
    children?: React.ReactNode;
}

export default function Narration({ recording, busy, onListen, onRemove, children }: Props) {
    return (
        <div className="flex flex-col gap-2">
            {(!recording || recording.status === 'failed') && (
                <ListenButton again={!!recording} busy={busy} onListen={onListen} />
            )}
            {recording?.status === 'generating' && !recording.audioUrl && (
                <p className="text-sm text-stone-600">Preparing the narration…</p>
            )}
            {recording?.status === 'failed' && <p className="text-sm text-red-700">{recording.problem}</p>}
            {children}
            {recording && <RemoveNarrationButton generating={recording.status === 'generating'} onRemove={onRemove} />}
        </div>
    );
}
