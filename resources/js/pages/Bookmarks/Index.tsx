import { Form, Link } from '@inertiajs/react';
import SaveOffline from '../../components/SaveOffline';
import RefreshWhileFetching from '../../components/RefreshWhileFetching';
import AppLayout from '../../layouts/AppLayout';
import type { Item } from '../../types';

export default function Index({ bookmarks }: { bookmarks: Item[] }) {
    return (
        <AppLayout title="Your list">
            {bookmarks.some((b) => b.fetching) && <RefreshWhileFetching />}
            <SaveOffline />
            <Form action="/bookmarks" method="post" resetOnSuccess className="mb-8 flex flex-col gap-2">
                {({ errors, processing }) => (
                    <>
                        <div className="flex gap-2">
                            <input
                                name="url"
                                type="url"
                                placeholder="Paste a link to read later"
                                className="grow rounded-md border border-stone-300 bg-white px-3 py-2"
                            />
                            <button disabled={processing} className="rounded-md bg-stone-900 px-4 py-2 text-white">
                                Save
                            </button>
                        </div>
                        {errors.url && <span className="text-sm text-red-700">{errors.url}</span>}
                    </>
                )}
            </Form>

            {bookmarks.length === 0 ? (
                <p className="text-stone-600">Nothing saved yet. Paste a link above to start your list.</p>
            ) : (
                <ul className="flex flex-col divide-y divide-stone-200">
                    {bookmarks.map((item) => (
                        <li key={item.id} className="flex items-start justify-between gap-4 py-4">
                            <Link href={`/bookmarks/${item.id}`} className="flex min-w-0 flex-col gap-1">
                                <span className="font-serif text-xl">
                                    {item.article?.status === 'ready' && item.article.title
                                        ? item.article.title
                                        : item.url}
                                </span>
                                <span className="truncate text-sm text-stone-500">
                                    {item.fetching
                                        ? 'Fetching the article…'
                                        : item.article?.status === 'failed'
                                          ? item.article.problem
                                          : item.article?.site_name || new URL(item.url).hostname}
                                </span>
                                {item.article?.excerpt && (
                                    <span className="line-clamp-2 text-sm text-stone-600">{item.article.excerpt}</span>
                                )}
                            </Link>
                            <Link
                                href={`/bookmarks/${item.id}`}
                                method="delete"
                                as="button"
                                className="shrink-0 text-sm text-stone-500 hover:text-red-700"
                            >
                                Remove
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
