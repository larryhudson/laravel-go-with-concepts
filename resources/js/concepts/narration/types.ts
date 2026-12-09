export interface Recording {
    status: 'generating' | 'ready' | 'failed';
    problem: string;
    audioUrl: string;
    // Segment "title" is the article's title, and segment "n" is paragraph n.
    timings: { id: string; start: number; end: number }[] | null;
}
