import type { Article } from '@/types/generated';

// Reader view's state: the article in a bookmark's row, and the article
// itself. Its actions, extract and forget, run through synchronizations, so
// it has no buttons.

export function ArticleSummary({
    article,
    url,
    fetching,
}: {
    article: Article | null;
    url: string;
    fetching: boolean;
}) {
    return (
        <>
            <span className="truncate text-sm text-stone-500">
                {fetching
                    ? 'Fetching the article…'
                    : article?.status === 'failed'
                      ? article.problem
                      : article?.site_name || new URL(url).hostname}
            </span>
            {article?.excerpt && <span className="line-clamp-2 text-sm text-stone-600">{article.excerpt}</span>}
        </>
    );
}

interface ViewProps {
    article: Article | null;
    url: string;
    fetching: boolean;
    titleRef?: React.Ref<HTMLHeadingElement>;
    contentRef?: React.Ref<HTMLDivElement>;
    // What other concepts show between the article's heading and its text.
    children?: React.ReactNode;
}

export function ArticleView({ article, url, fetching, titleRef, contentRef, children }: ViewProps) {
    const original = (
        <a href={url} className="underline" target="_blank" rel="noreferrer">
            {article?.status === 'ready' ? 'Original' : 'Open the original page'}
        </a>
    );

    if (fetching) return <p className="mt-6 text-stone-600">Fetching the article…</p>;

    if (article?.status === 'failed') {
        return (
            <div className="mt-6 flex flex-col gap-2">
                <p className="text-stone-700">{article.problem}</p>
                {original}
            </div>
        );
    }

    if (!article) return null;

    return (
        <article className="mx-auto mt-6 max-w-prose">
            <h1 ref={titleRef} className="font-serif text-4xl leading-tight">
                {article.title}
            </h1>
            <p className="mt-2 text-sm text-stone-500">
                {[...new Set([article.byline, article.site_name].filter(Boolean))].join(' · ')} {original}
            </p>
            {children}
            <div
                ref={contentRef}
                className="reader mt-8 font-serif text-xl leading-relaxed"
                dangerouslySetInnerHTML={{ __html: article.content }}
            />
        </article>
    );
}
