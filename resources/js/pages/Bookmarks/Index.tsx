import { Form, Link, useRemember } from '@inertiajs/react';
import SaveOffline from '../../components/SaveOffline';
import RefreshWhileFetching from '../../components/RefreshWhileFetching';
import AppLayout from '../../layouts/AppLayout';
import type { Item } from '../../types';

const tabs = {
    all: { label: 'All', empty: 'Nothing saved yet. Paste a link above to start your list.' },
    unread: { label: 'Unread', empty: 'Nothing unread.' },
    reading: { label: 'In progress', empty: 'Nothing in progress.' },
    finished: { label: 'Finished', empty: 'Nothing finished yet.' },
};

type Tab = keyof typeof tabs;

function stateOf(item: Item): Exclude<Tab, 'all'> {
    if (item.progress?.finishedAt) return 'finished';

    return item.progress ? 'reading' : 'unread';
}

export default function Index({ bookmarks }: { bookmarks: Item[] }) {
    const [tab, setTab] = useRemember<Tab>('all', 'list-tab');
    const shown = tab === 'all' ? bookmarks : bookmarks.filter((item) => stateOf(item) === tab);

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

            <nav className="mb-2 flex gap-1 overflow-x-auto text-sm">
                {(Object.keys(tabs) as Tab[]).map((key) => (
                    <button
                        key={key}
                        type="button"
                        onClick={() => setTab(key)}
                        aria-pressed={tab === key}
                        className={`shrink-0 rounded-full px-3 py-1 ${tab === key ? 'bg-stone-900 text-white' : 'text-stone-600 hover:bg-stone-200'}`}
                    >
                        {tabs[key].label}
                    </button>
                ))}
            </nav>

            {shown.length === 0 ? (
                <p className="py-4 text-stone-600">{tabs[tab].empty}</p>
            ) : (
                <ul className="flex flex-col divide-y divide-stone-200">
                    {shown.map((item) => (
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
                                <Progress item={item} />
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

function Progress({ item }: { item: Item }) {
    if (!item.progress) return null;
    const finished = Boolean(item.progress.finishedAt);
    const percent = finished ? 100 : item.progress.percent;

    return (
        <span className="mt-1 flex items-center gap-2 text-xs text-stone-500">
            <span className="h-1 w-24 overflow-hidden rounded-full bg-stone-200" aria-hidden>
                <span className="block h-full bg-stone-700" style={{ width: `${percent}%` }} />
            </span>
            {finished ? 'Finished' : `${percent}% read`}
        </span>
    );
}
