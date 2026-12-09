import { Form, Link, usePage } from '@inertiajs/react';
import { useRef } from 'react';
import NarrationPlayer from '../../components/NarrationPlayer';
import ReadingProgress from '../../components/ReadingProgress';
import RefreshWhileFetching from '../../components/RefreshWhileFetching';
import AppLayout from '../../layouts/AppLayout';
import type { Item, Recording } from '../../types';

export default function Show({ bookmark, narration }: { bookmark: Item; narration: Recording | null }) {
    const article = bookmark.article;
    const { status } = usePage<{ status: string | null }>().props;
    const title = useRef<HTMLHeadingElement>(null);
    const content = useRef<HTMLDivElement>(null);

    return (
        <AppLayout title={article?.title || bookmark.url}>
            {bookmark.fetching && <RefreshWhileFetching />}
            <Link href="/" className="text-sm text-stone-500 hover:text-stone-900">
                ← Your list
            </Link>

            {bookmark.fetching && <p className="mt-6 text-stone-600">Fetching the article…</p>}

            {article?.status === 'failed' && (
                <div className="mt-6 flex flex-col gap-2">
                    <p className="text-stone-700">{article.problem}</p>
                    <a href={bookmark.url} className="underline" target="_blank" rel="noreferrer">
                        Open the original page
                    </a>
                </div>
            )}

            {article?.status === 'ready' && (
                <article className="mx-auto mt-6 max-w-prose">
                    <h1 ref={title} className="font-serif text-4xl leading-tight">
                        {article.title}
                    </h1>
                    <p className="mt-2 text-sm text-stone-500">
                        {[...new Set([article.byline, article.site_name].filter(Boolean))].join(' · ')}{' '}
                        <a href={bookmark.url} className="underline" target="_blank" rel="noreferrer">
                            Original
                        </a>
                    </p>
                    <ReadingProgress bookmark={bookmark.id} progress={bookmark.progress} content={content} />
                    <Narration bookmark={bookmark} narration={narration} status={status}>
                        {narration?.audioUrl && (
                            <NarrationPlayer recording={narration} title={title} content={content} />
                        )}
                    </Narration>
                    <div
                        ref={content}
                        className="reader mt-8 font-serif text-xl leading-relaxed"
                        dangerouslySetInnerHTML={{ __html: article.content }}
                    />
                </article>
            )}
        </AppLayout>
    );
}

interface NarrationProps {
    bookmark: Item;
    narration: Recording | null;
    status: string | null;
    children: React.ReactNode;
}

function Narration({ bookmark, narration, status, children }: NarrationProps) {
    const canListen = !narration || narration.status === 'failed';

    return (
        <div className="sticky top-0 z-10 mt-6 flex flex-col gap-2 bg-stone-50/95 py-3">
            {narration?.status === 'generating' && <RefreshWhileFetching only={['narration']} />}
            {canListen && (
                <Form action={`/bookmarks/${bookmark.id}/narration`} method="post">
                    {({ processing }) => (
                        <button
                            disabled={processing}
                            className="rounded-md border border-stone-300 bg-white px-4 py-2 text-sm hover:bg-stone-100"
                        >
                            {processing ? 'Starting…' : narration ? 'Try listening again' : '▶ Listen'}
                        </button>
                    )}
                </Form>
            )}
            {narration?.status === 'generating' && !narration.audioUrl && (
                <p className="text-sm text-stone-600">Preparing the narration…</p>
            )}
            {narration?.status === 'failed' && <p className="text-sm text-red-700">{narration.problem}</p>}
            {status && <p className="text-sm text-red-700">{status}</p>}
            {children}
            {narration && (
                <Link
                    href={`/bookmarks/${bookmark.id}/narration`}
                    method="delete"
                    as="button"
                    className="self-start text-sm text-stone-500 hover:text-red-700"
                >
                    {narration.status === 'generating' ? 'Stop and remove narration' : 'Remove narration'}
                </Link>
            )}
        </div>
    );
}
