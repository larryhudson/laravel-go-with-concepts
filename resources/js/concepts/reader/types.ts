export interface Article {
    status: 'ready' | 'failed';
    url: string;
    title: string;
    byline: string;
    site_name: string;
    excerpt: string;
    // Each paragraph is marked data-paragraph="n"; see paragraphs.ts.
    content: string;
    problem: string;
}
