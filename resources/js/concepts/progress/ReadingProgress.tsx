import { useEffect, useRef, useState } from 'react';
import ProgressBar from '@/ui/ProgressBar';
import { MarkButton } from './Progress';
import type { Progress } from '@/types/generated';

export type Place = Pick<Progress, 'paragraph' | 'within' | 'percent'>;

interface Props {
    progress: Progress | null;
    // The article's text, and its paragraphs in order, which the page gets
    // from Reader view.
    content: React.RefObject<HTMLElement | null>;
    paragraphs: (content: HTMLElement) => HTMLElement[];
    onPlace: (place: Place, leaving: boolean) => void;
    onFinish: () => void;
    onUnread: () => void;
}

// Room left above a paragraph when jumping back to it, so the sticky player
// doesn't cover it...
const TOP = 112;

// Reading progress on the reader page: opens the article where you left
// off, remembers your place as you scroll, and marks the article finished
// when you reach its end. The page keys it by article, so it starts afresh
// for each one.
export default function ReadingProgress({ progress, content, paragraphs: find, onPlace, onFinish, onUnread }: Props) {
    const [percent, setPercent] = useState(progress?.percent ?? 0);
    const [finished, setFinished] = useState(Boolean(progress?.finishedAt));
    const sent = useRef(placeOf(progress));
    const finishedRef = useRef(finished);
    finishedRef.current = finished;
    const report = useRef({ onPlace, onFinish });
    report.current = { onPlace, onFinish };

    useEffect(() => {
        const element = content.current;
        if (!element) return;
        const paragraphs = find(element);

        // Only your own scrolling moves your place: the jump back to it, and
        // the page reflowing as fonts and images arrive, must not...
        let reading = false;
        let timer: number | undefined;
        const startReading = () => (reading = true);

        const place = progress ? paragraphs[progress.paragraph] : undefined;
        if (place && (progress?.paragraph || progress?.within)) {
            void settled(element).then(() => {
                if (reading) return;
                const rect = place.getBoundingClientRect();
                window.scrollTo({
                    top: rect.top + window.scrollY + (rect.height * (progress?.within ?? 0)) / 1000 - TOP,
                });
            });
        }

        const measure = () => {
            const paragraph = Math.max(
                paragraphs.findLastIndex((p) => p.getBoundingClientRect().top <= TOP),
                0,
            );
            const rect = paragraphs[paragraph]?.getBoundingClientRect();
            const within = rect ? Math.round(Math.min(Math.max((TOP - rect.top) / rect.height, 0), 1) * 1000) : 0;
            const scrollable = document.documentElement.scrollHeight - window.innerHeight;
            const last = paragraphs.at(-1);
            const atEnd = !last || last.getBoundingClientRect().bottom <= window.innerHeight;

            return {
                paragraph,
                within,
                percent: atEnd ? 100 : Math.round((Math.max(window.scrollY, 0) / Math.max(scrollable, 1)) * 100),
                atEnd,
            };
        };

        // When you leave the page within the app, the article is already
        // detached by the time this saves, and a detached article measures as
        // read to the end, so leaving uses the last measurement from scrolling.
        let latest: ReturnType<typeof measure> | undefined;

        const save = (keepalive = false) => {
            window.clearTimeout(timer);
            if (!reading) return;
            const now = element.isConnected ? measure() : latest;
            if (!now) return;
            if (now.atEnd && !finishedRef.current) {
                setFinished(true);
                report.current.onFinish();
            }
            const place = placeOf(now);
            if (JSON.stringify(place) === JSON.stringify(sent.current)) return;
            sent.current = place;
            report.current.onPlace(place, keepalive);
        };

        const onScroll = () => {
            latest = measure();
            setPercent(latest.percent);
            window.clearTimeout(timer);
            timer = window.setTimeout(save, 1000);
        };
        const onHide = () => save(true);
        const onVisibility = () => document.visibilityState === 'hidden' && save(true);

        const gestures = ['wheel', 'touchstart', 'keydown', 'pointerdown'] as const;
        gestures.forEach((gesture) => window.addEventListener(gesture, startReading, { passive: true }));
        window.addEventListener('scroll', onScroll, { passive: true });
        window.addEventListener('pagehide', onHide);
        document.addEventListener('visibilitychange', onVisibility);

        return () => {
            save(true);
            gestures.forEach((gesture) => window.removeEventListener(gesture, startReading));
            window.removeEventListener('scroll', onScroll);
            window.removeEventListener('pagehide', onHide);
            document.removeEventListener('visibilitychange', onVisibility);
        };
        // Only on opening the article: later prop updates must not jump the page...
    }, []);

    const markFinished = () => {
        setFinished(true);
        onFinish();
    };

    const markUnread = () => {
        setFinished(false);
        setPercent(0);
        sent.current = placeOf(null);
        window.scrollTo({ top: 0 });
        onUnread();
    };

    return (
        <>
            <ProgressBar percent={percent} className="fixed inset-x-0 top-0 z-20 h-1" />
            <p className="mt-2 flex items-center gap-3 text-sm text-stone-500">
                <span>{finished ? 'Finished' : percent > 0 ? `${percent}% read` : 'Unread'}</span>
                <MarkButton finished={finished} onMark={finished ? markUnread : markFinished} />
            </p>
        </>
    );
}

// Settled resolves once the article's fonts and images have loaded, or after
// two seconds, so the jump back to your place lands where the text will stay...
function settled(content: HTMLElement): Promise<unknown> {
    const images = [...content.querySelectorAll('img')]
        .filter((image) => !image.complete)
        .map(
            (image) =>
                new Promise((done) => {
                    image.addEventListener('load', done, { once: true });
                    image.addEventListener('error', done, { once: true });
                }),
        );

    return Promise.race([
        Promise.all([document.fonts.ready, ...images]),
        new Promise((done) => window.setTimeout(done, 2000)),
    ]);
}

function placeOf(progress: Place | null): Place {
    return { paragraph: progress?.paragraph ?? 0, within: progress?.within ?? 0, percent: progress?.percent ?? 0 };
}
