export interface SharedProps {
    name: string;
    user: { name: string; email: string } | null;
    [key: string]: unknown;
}

export interface Article {
    status: 'ready' | 'failed';
    url: string;
    title: string;
    byline: string;
    site_name: string;
    excerpt: string;
    content: string;
    problem: string;
}

export interface Item {
    id: number;
    url: string;
    savedAt: string;
    article: Article | null;
    fetching: boolean;
    progress: Progress | null;
}

export interface Progress {
    paragraph: number;
    within: number;
    percent: number;
    finishedAt: string | null;
    updatedAt: string;
}

export interface Recording {
    status: 'generating' | 'ready' | 'failed';
    problem: string;
    audioUrl: string;
    timings: { id: string; start: number; end: number }[] | null;
}
