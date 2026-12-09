import { gestures } from '@/concepts';
import AppLayout from '../layouts/AppLayout';

interface Concept {
    key: string;
    name: string;
    purpose: string;
    principles: string[];
    actions: { name: string; summary: string }[];
    worksWith: string[] | null;
}

export default function Guide({ app, concepts }: { app: string; concepts: Concept[] }) {
    return (
        <AppLayout title="Guide">
            <h1 className="font-serif text-4xl">How {app} works</h1>
            <p className="mt-2 text-stone-600">
                Each part of the app has one job. They're listed in the order they build on each other.
            </p>
            <div className="mt-8 flex flex-col gap-10">
                {concepts.map((concept) => (
                    <section key={concept.key} id={concept.key} className="flex flex-col gap-3">
                        <h2 className="font-serif text-2xl">{concept.name}</h2>
                        <p className="text-lg">{concept.purpose}</p>
                        <h3 className="text-sm font-semibold uppercase tracking-wide text-stone-500">How it works</h3>
                        <ul className="list-disc pl-5">
                            {concept.principles.map((p) => (
                                <li key={p}>{p}</li>
                            ))}
                        </ul>
                        <h3 className="text-sm font-semibold uppercase tracking-wide text-stone-500">Actions</h3>
                        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
                            {concept.actions.map((a) => (
                                <div key={a.name} className="contents">
                                    <dt className="font-semibold capitalize">{a.name}</dt>
                                    <dd className="flex flex-col gap-2">
                                        {a.summary}
                                        {gestures[concept.key]?.[a.name] && (
                                            <div inert className="flex">
                                                {gestures[concept.key][a.name]}
                                            </div>
                                        )}
                                    </dd>
                                </div>
                            ))}
                        </dl>
                        {concept.worksWith?.length ? (
                            <>
                                <h3 className="text-sm font-semibold uppercase tracking-wide text-stone-500">
                                    Works with
                                </h3>
                                <ul className="list-disc pl-5">
                                    {concept.worksWith.map((s) => (
                                        <li key={s}>{s}</li>
                                    ))}
                                </ul>
                            </>
                        ) : null}
                    </section>
                ))}
            </div>
        </AppLayout>
    );
}
