import { gestures } from '@/concepts';
import { BookmarkList, BookmarkRow } from '@/concepts/bookmark/Bookmark';
import { ProgressSummary } from '@/concepts/progress/Progress';
import { ArticleSummary } from '@/concepts/reader/Reader';
import type { Gesture, GuidePage } from '@/types/generated';
import { Link, usePage } from '@inertiajs/react';
import AppLayout from '../layouts/AppLayout';
import type { SharedProps } from '../types';

export default function Guide({ app, concepts, example }: GuidePage) {
    // Indexed by the names the server sends.
    const actionGestures: Record<string, Partial<Record<string, Gesture>>> = gestures;
    const { user } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Guide">
            <h1 className="font-serif text-4xl">How {app} works</h1>
            <p className="mt-2 text-stone-600">
                Each part of the app has one job. They're listed in the order they build on each other.
            </p>
            {user?.developer && (
                <Link href="/guide/internals" className="mt-2 inline-block text-sm text-stone-500 underline">
                    Developer guide: how it's built →
                </Link>
            )}
            <p className="mt-6 text-sm text-stone-500">The examples below all describe this saved link:</p>
            <div inert>
                <BookmarkList empty="">
                    {[
                        <BookmarkRow
                            key="example"
                            url={example.bookmark.url}
                            title={example.article.title}
                            href={example.bookmark.url}
                        >
                            <ArticleSummary article={example.article} url={example.bookmark.url} fetching={false} />
                            <ProgressSummary percent={example.progress.percent} />
                        </BookmarkRow>,
                    ]}
                </BookmarkList>
            </div>
            <div className="mt-8 flex flex-col gap-10">
                {(concepts ?? []).map((concept) => (
                    <section key={concept.key} id={concept.key} className="flex flex-col gap-3">
                        <h2 className="font-serif text-2xl">{concept.name}</h2>
                        <p className="text-lg">{concept.purpose}</p>
                        {concept.principles?.[0] && <p className="text-stone-700">{concept.principles[0]}</p>}
                        <details className="group text-stone-700">
                            <summary className="cursor-pointer text-sm text-stone-500 hover:text-stone-900">
                                More about {concept.name.toLowerCase()}
                            </summary>
                            <div className="mt-3 flex flex-col gap-3">
                                {(concept.principles?.length ?? 0) > 1 && (
                                    <ul className="list-disc pl-5">
                                        {concept.principles?.slice(1).map((p) => (
                                            <li key={p}>{p}</li>
                                        ))}
                                    </ul>
                                )}
                                <h3 className="text-sm font-semibold tracking-wide text-stone-500 uppercase">
                                    What you can do
                                </h3>
                                <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
                                    {(concept.actions ?? []).map((a) => (
                                        <div key={a.name} className="contents">
                                            <dt className="font-semibold capitalize">{a.name}</dt>
                                            <dd className="flex flex-col gap-2">
                                                {a.summary}
                                                {actionGestures[concept.key]?.[a.name] && (
                                                    <div inert className="flex">
                                                        {actionGestures[concept.key][a.name]?.(example)}
                                                    </div>
                                                )}
                                            </dd>
                                        </div>
                                    ))}
                                </dl>
                                {concept.worksWith?.length ? (
                                    <>
                                        <h3 className="text-sm font-semibold tracking-wide text-stone-500 uppercase">
                                            Works with
                                        </h3>
                                        <ul className="list-disc pl-5">
                                            {concept.worksWith.map((s) => (
                                                <li key={s}>{s}</li>
                                            ))}
                                        </ul>
                                    </>
                                ) : null}
                            </div>
                        </details>
                    </section>
                ))}
            </div>
        </AppLayout>
    );
}
