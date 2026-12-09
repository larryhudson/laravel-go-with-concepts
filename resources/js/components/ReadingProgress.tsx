import { useEffect, useRef, useState } from 'react';
import { paragraphsOf } from '../paragraphs';
import type { Progress } from '../types';

interface Props {
    bookmark: number;
    progress: Progress | null;
    content: React.RefObject<HTMLElement | null>;
}

// Room left above a paragraph when jumping back to it, so the sticky player
// doesn't cover it...
const TOP = 112;

// Reading progress on the reader page: opens the article where you left
// off, remembers your place as you scroll, and marks the article finished
// when you reach its end.
export default function ReadingProgress({ bookmark, progress, content }: Props) {
    const [percent, setPercent] = useState(progress?.percent ?? 0);
    const [finished, setFinished] = useState(Boolean(progress?.finishedAt));
    const sent = useRef(placeOf(progress));
    const finishedRef = useRef(finished);
    finishedRef.current = finished;

    useEffect(() => {
        const element = content.current;
        if (!element) return;
        const paragraphs = paragraphsOf(element);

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

        const save = (keepalive = false) => {
            window.clearTimeout(timer);
            if (!reading) return;
            const now = measure();
            if (now.atEnd && !finishedRef.current) {
                setFinished(true);
                send('POST', `/bookmarks/${bookmark}/finish`);
            }
            const place = placeOf(now);
            if (JSON.stringify(place) === JSON.stringify(sent.current)) return;
            sent.current = place;
            send('PUT', `/bookmarks/${bookmark}/place`, place, keepalive);
        };

        const onScroll = () => {
            setPercent(measure().percent);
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
    }, [bookmark]);

    const markFinished = () => {
        setFinished(true);
        send('POST', `/bookmarks/${bookmark}/finish`);
    };

    const markUnread = () => {
        setFinished(false);
        setPercent(0);
        sent.current = placeOf(null);
        window.scrollTo({ top: 0 });
        send('DELETE', `/bookmarks/${bookmark}/place`);
    };

    return (
        <>
            <div className="fixed inset-x-0 top-0 z-20 h-1 bg-transparent" aria-hidden>
                <div className="h-full bg-stone-800 transition-[width]" style={{ width: `${percent}%` }} />
            </div>
            <p className="mt-2 flex items-center gap-3 text-sm text-stone-500">
                <span>{finished ? 'Finished' : percent > 0 ? `${percent}% read` : 'Unread'}</span>
                <button
                    type="button"
                    onClick={finished ? markUnread : markFinished}
                    className="underline hover:text-stone-900"
                >
                    {finished ? 'Mark as unread' : 'Mark as finished'}
                </button>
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

function placeOf(progress: Pick<Progress, 'paragraph' | 'within' | 'percent'> | null) {
    return { paragraph: progress?.paragraph ?? 0, within: progress?.within ?? 0, percent: progress?.percent ?? 0 };
}

// Progress is saved in the background, so it doesn't follow the redirect
// and drops the request quietly when offline...
function send(method: string, url: string, body?: object, keepalive = false) {
    const token = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/)?.[1];

    fetch(url, {
        method,
        keepalive,
        redirect: 'manual',
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}),
        },
        body: body ? JSON.stringify(body) : undefined,
    }).catch(() => {});
}
