import { Link, router, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';
import RefreshWhileFetching from '../../components/RefreshWhileFetching';
import Narration from '@/concepts/narration/Narration';
import NarrationPlayer from '@/concepts/narration/NarrationPlayer';
import type { Recording } from '@/concepts/narration/types';
import ReadingProgress from '@/concepts/progress/ReadingProgress';
import type { Place } from '@/concepts/progress/types';
import { paragraphsOf } from '@/concepts/reader/paragraphs';
import { ArticleView } from '@/concepts/reader/Reader';
import AppLayout from '../../layouts/AppLayout';
import type { Item } from '../../types';

export default function Show({ bookmark, narration }: { bookmark: Item; narration: Recording | null }) {
    const article = bookmark.article;
    const { status } = usePage<{ status: string | null }>().props;
    const title = useRef<HTMLHeadingElement>(null);
    const content = useRef<HTMLDivElement>(null);
    const [starting, setStarting] = useState(false);
    const speaking = useRef<HTMLElement | null>(null);

    const narrationURL = `/bookmarks/${bookmark.id}/narration`;
    const listen = () =>
        router.post(
            narrationURL,
            {},
            { preserveScroll: true, onStart: () => setStarting(true), onFinish: () => setStarting(false) },
        );
    const forget = () => router.delete(narrationURL, { preserveScroll: true });

    // Narration says which segment it's speaking; Reader view's numbering
    // says which paragraph that is.
    const follow = (segment: string | null, playing: boolean) => {
        const element =
            segment === 'title'
                ? title.current
                : segment && content.current
                  ? paragraphsOf(content.current)[Number(segment)]
                  : null;
        speaking.current?.classList.remove('speaking');
        element?.classList.add('speaking');
        if (element && playing) element.scrollIntoView({ block: 'center', behavior: 'smooth' });
        speaking.current = element ?? null;
    };

    const placeURL = `/bookmarks/${bookmark.id}/place`;

    return (
        <AppLayout title={article?.title || bookmark.url}>
            {bookmark.fetching && <RefreshWhileFetching />}
            <Link href="/" className="text-sm text-stone-500 hover:text-stone-900">
                ← Your list
            </Link>

            <ArticleView
                article={article}
                url={bookmark.url}
                fetching={bookmark.fetching}
                titleRef={title}
                contentRef={content}
            >
                <ReadingProgress
                    key={bookmark.id}
                    progress={bookmark.progress}
                    content={content}
                    paragraphs={paragraphsOf}
                    onPlace={(place: Place, leaving) => send('PUT', placeURL, place, leaving)}
                    onFinish={() => send('POST', `/bookmarks/${bookmark.id}/finish`)}
                    onUnread={() => send('DELETE', placeURL)}
                />
                <div className="sticky top-0 z-10 mt-6 flex flex-col gap-2 bg-stone-50/95 py-3">
                    {narration?.status === 'generating' && <RefreshWhileFetching only={['narration']} />}
                    <Narration recording={narration} busy={starting} onListen={listen} onRemove={forget}>
                        {narration?.audioUrl && <NarrationPlayer recording={narration} onSegment={follow} />}
                    </Narration>
                    {status && <p className="text-sm text-red-700">{status}</p>}
                </div>
            </ArticleView>
        </AppLayout>
    );
}

// Reading progress is saved in the background, so it doesn't follow the
// redirect, drops the request quietly when offline, and can finish after you
// leave the page (keepalive).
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
