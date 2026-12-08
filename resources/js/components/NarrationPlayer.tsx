import Hls from 'hls.js';
import { useEffect, useRef, useState } from 'react';
import type { Recording } from '../types';

// Keep in step with blocks in concepts/reader/reader.go.
const paragraphSelector = 'p, h1, h2, h3, h4, h5, h6, li, blockquote, pre, div, figcaption, td, th, dd, dt';

// The paragraphs the server narrated, in the same order: segment "0" is the
// title, and segment n is the nth innermost non-empty block of the article.
function spokenElements(title: HTMLElement, content: HTMLElement): HTMLElement[] {
    const blocks = [...content.querySelectorAll<HTMLElement>(paragraphSelector)].filter(
        (block) => !block.querySelector(paragraphSelector) && block.textContent?.trim(),
    );

    return [title, ...blocks];
}

interface Props {
    recording: Recording;
    title: React.RefObject<HTMLElement | null>;
    content: React.RefObject<HTMLElement | null>;
}

export default function NarrationPlayer({ recording, title, content }: Props) {
    const audio = useRef<HTMLAudioElement>(null);
    // The source stays fixed once playback starts, even when the finished
    // recording replaces the growing stream...
    const [source] = useState(recording.audioUrl);
    const timings = useRef(recording.timings ?? []);
    timings.current = recording.timings ?? [];

    useEffect(() => {
        const element = audio.current;
        if (!element || !source) return;

        // Native HLS in Chrome and Safari treats a recording that is still
        // growing as a live broadcast and jumps to its newest audio, so prefer
        // hls.js, starting at the beginning and never catching up...
        if (source.endsWith('.m3u8') && Hls.isSupported()) {
            const hls = new Hls({
                startPosition: 0,
                maxLiveSyncPlaybackRate: 1,
            });
            hls.loadSource(source);
            hls.attachMedia(element);
            return () => hls.destroy();
        }

        element.src = source;
    }, [source]);

    useEffect(() => {
        const element = audio.current;
        if (!element || !title.current || !content.current) return;

        const spoken = spokenElements(title.current, content.current);
        let current: HTMLElement | undefined;

        const follow = () => {
            const time = element.currentTime;
            const timing = timings.current.findLast((t) => t.start <= time);
            const next = timing && time < timing.end + 0.5 ? spoken[Number(timing.id)] : undefined;
            if (next === current) return;

            current?.classList.remove('speaking');
            next?.classList.add('speaking');
            if (next && !element.paused) next.scrollIntoView({ block: 'center', behavior: 'smooth' });
            current = next;
        };

        element.addEventListener('timeupdate', follow);
        return () => {
            element.removeEventListener('timeupdate', follow);
            current?.classList.remove('speaking');
        };
    }, [title, content]);

    return <audio ref={audio} controls className="w-full" />;
}
