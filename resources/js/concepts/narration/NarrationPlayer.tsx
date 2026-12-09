import Hls from 'hls.js';
import { useEffect, useRef, useState } from 'react';
import type { Recording } from '@/types/generated';

interface Props {
    recording: Recording;
    // Called with the segment being spoken ("title", or a paragraph number),
    // or null between segments, so the page can follow along in the text.
    onSegment?: (segment: string | null, playing: boolean) => void;
}

export default function NarrationPlayer({ recording, onSegment }: Props) {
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

    const report = useRef(onSegment);
    report.current = onSegment;

    useEffect(() => {
        const element = audio.current;
        if (!element) return;

        let current: string | null = null;
        const follow = () => {
            const time = element.currentTime;
            const timing = timings.current.findLast((t) => t.start <= time);
            const next = timing && time < timing.end + 0.5 ? timing.id : null;
            if (next === current) return;

            current = next;
            report.current?.(next, !element.paused);
        };

        element.addEventListener('timeupdate', follow);
        return () => element.removeEventListener('timeupdate', follow);
    }, []);

    return <audio ref={audio} controls className="w-full" />;
}
