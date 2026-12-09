import { Link } from '@inertiajs/react';
import type { InternalsEntry, InternalsPage } from '@/types/generated';
import AppLayout from '../layouts/AppLayout';

const label = 'text-sm font-semibold tracking-wide text-stone-500 uppercase';

// The developer guide: concepts and the mechanisms behind them, with the
// detail a maintainer needs and each one's design journal.
export default function Internals({ app, concepts, mechanisms, syncs }: InternalsPage) {
    return (
        <AppLayout title="Developer guide">
            <Link href="/guide" className="text-sm text-stone-500 hover:text-stone-900">
                ← User guide
            </Link>
            <h1 className="mt-4 font-serif text-4xl">How {app} is built</h1>
            <p className="mt-2 text-stone-600">
                Concepts are what users see, in dependence order. Mechanisms do work behind the scenes for concepts and
                never appear in the user guide. Both are generated from the specs in the code.
            </p>
            <nav className="mt-4 flex flex-wrap gap-x-4 gap-y-1 text-sm">
                {[...(concepts ?? []), ...(mechanisms ?? [])].map((entry) => (
                    <a key={entry.package} href={`#${entry.package}`} className="underline">
                        {entry.name}
                    </a>
                ))}
                <a href="#syncs" className="underline">
                    Synchronizations
                </a>
            </nav>

            <h2 className="mt-10 font-serif text-3xl">Concepts</h2>
            {(concepts ?? []).map((entry) => (
                <Entry key={entry.package} entry={entry} />
            ))}

            <h2 className="mt-12 font-serif text-3xl">Mechanisms</h2>
            {(mechanisms ?? []).map((entry) => (
                <Entry key={entry.package} entry={entry} />
            ))}

            <h2 id="syncs" className="mt-12 font-serif text-3xl">
                Synchronizations
            </h2>
            <ul className="mt-4 flex flex-col gap-3">
                {(syncs ?? []).map((sync) => (
                    <li key={sync.notation}>
                        <code className="text-sm">{sync.notation}</code>
                        <p className="text-stone-600">{sync.says}</p>
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}

function Entry({ entry }: { entry: InternalsEntry }) {
    return (
        <section id={entry.package} className="mt-8 flex flex-col gap-3 border-t border-stone-200 pt-6">
            <h3 className="font-serif text-2xl">
                {entry.name}
                {entry.types?.length ? <span className="text-stone-500"> [{entry.types.join(', ')}]</span> : null}
            </h3>
            <code className="text-sm text-stone-500">{entry.package}</code>
            <p className="text-lg">{entry.purpose}</p>
            {entry.uses?.length ? <p className="text-sm text-stone-600">Uses {entry.uses.join(', ')}.</p> : null}
            {entry.usedBy?.length ? <p className="text-sm text-stone-600">Used by {entry.usedBy.join(', ')}.</p> : null}

            <h4 className={label}>State</h4>
            <pre className="overflow-x-auto rounded-md bg-stone-100 p-3 text-sm">{entry.state}</pre>

            <h4 className={label}>Actions</h4>
            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2">
                {(entry.actions ?? []).map((a) => (
                    <div key={a.name} className="contents">
                        <dt>
                            <code className="text-sm">{a.code}</code>
                        </dt>
                        <dd>{a.summary}</dd>
                    </div>
                ))}
            </dl>

            <h4 className={label}>Operational principles</h4>
            <ul className="flex flex-col gap-2">
                {(entry.principles ?? []).map((p) => (
                    <li key={p.id}>
                        {p.says}
                        <br />
                        <code className="text-xs text-stone-500">{p.test}</code>
                    </li>
                ))}
            </ul>

            <details>
                <summary className="cursor-pointer text-sm text-stone-500 hover:text-stone-900">Design journal</summary>
                <Journal text={entry.journal} />
            </details>
        </section>
    );
}

// Journal renders a JOURNAL.md, which uses only headings, paragraphs, lists
// and inline code. Its title repeats the entry's name, so it's skipped.
function Journal({ text }: { text: string }) {
    const blocks = text.split(/\n\s*\n/).filter((block) => block.trim() && !block.startsWith('# '));

    return (
        <div className="mt-3 flex flex-col gap-3 rounded-md bg-white p-4 text-sm leading-relaxed text-stone-700">
            {blocks.map((block, i) => {
                if (block.startsWith('## ')) {
                    return (
                        <h5 key={i} className="mt-2 font-semibold text-stone-900">
                            {inline(block.slice(3))}
                        </h5>
                    );
                }
                if (block.startsWith('- ')) {
                    return (
                        <ul key={i} className="list-disc pl-5">
                            {block.split(/\n- /).map((item, j) => (
                                <li key={j}>{inline(item.replace(/^- /, ''))}</li>
                            ))}
                        </ul>
                    );
                }

                return <p key={i}>{inline(block)}</p>;
            })}
        </div>
    );
}

function inline(text: string) {
    return text.split(/(`[^`]+`)/).map((part, i) =>
        part.startsWith('`') ? (
            <code key={i} className="rounded bg-stone-100 px-1">
                {part.slice(1, -1)}
            </code>
        ) : (
            part
        ),
    );
}
