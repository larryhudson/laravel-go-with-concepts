import type { Progress } from '@/concepts/progress/types';
import type { Article } from '@/concepts/reader/types';

export interface SharedProps {
    name: string;
    user: { name: string; email: string } | null;
    [key: string]: unknown;
}

// A bookmark as the list and reader pages get it: Bookmark's own fields with
// what Reader view and Reading progress know about it (handlers/bookmarks).
export interface Item {
    id: number;
    url: string;
    savedAt: string;
    article: Article | null;
    fetching: boolean;
    progress: Progress | null;
}
