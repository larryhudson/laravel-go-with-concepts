import { router, usePage, useRemember } from '@inertiajs/react';
import { useState } from 'react';
import RefreshWhileFetching from '../../components/RefreshWhileFetching';
import { BookmarkList, BookmarkRow, SaveLinkForm } from '@/concepts/bookmark/Bookmark';
import SaveOffline from '@/concepts/download/SaveOffline';
import { useOfflineList } from '@/concepts/download/device';
import { emptyTab, ProgressSummary, type ProgressTab, progressTabs, tabOf } from '@/concepts/progress/Progress';
import { ArticleSummary } from '@/concepts/reader/Reader';
import Tabs from '@/ui/Tabs';
import AppLayout from '../../layouts/AppLayout';
import type { IndexPage } from '@/types/generated';

export default function Index({ bookmarks: saved }: IndexPage) {
    const bookmarks = saved ?? [];
    const { errors } = usePage<{ errors: Record<string, string> }>().props;
    const offline = useOfflineList();
    const [saving, setSaving] = useState(false);
    const [tab, setTab] = useRemember<ProgressTab>('all', 'list-tab');
    const shown = tab === 'all' ? bookmarks : bookmarks.filter((item) => tabOf(item.progress) === tab);

    const save = (url: string, clear: () => void) =>
        router.post(
            '/bookmarks',
            { url },
            { onStart: () => setSaving(true), onFinish: () => setSaving(false), onSuccess: clear },
        );

    return (
        <AppLayout title="Your list">
            {bookmarks.some((b) => b.fetching) && <RefreshWhileFetching />}
            <SaveOffline {...offline} />
            <SaveLinkForm error={errors?.url} busy={saving} onSave={save} />
            <Tabs tabs={progressTabs} value={tab} onChange={setTab} />
            <BookmarkList empty={emptyTab[tab]}>
                {shown.map((item) => (
                    <BookmarkRow
                        key={item.id}
                        url={item.url}
                        title={item.article?.status === 'ready' ? item.article.title : undefined}
                        href={`/bookmarks/${item.id}`}
                        onOpen={() => router.visit(`/bookmarks/${item.id}`)}
                        onRemove={() => router.delete(`/bookmarks/${item.id}`)}
                    >
                        <ArticleSummary article={item.article} url={item.url} fetching={item.fetching} />
                        {item.progress && (
                            <ProgressSummary
                                percent={item.progress.percent}
                                finished={Boolean(item.progress.finishedAt)}
                            />
                        )}
                    </BookmarkRow>
                ))}
            </BookmarkList>
        </AppLayout>
    );
}
