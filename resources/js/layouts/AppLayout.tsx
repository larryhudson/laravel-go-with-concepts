import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedProps } from '../types';

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { user } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-stone-50 text-stone-900">
            <Head title={title} />
            <header className="border-b border-stone-200 bg-white">
                <nav className="mx-auto flex max-w-3xl items-center justify-between gap-4 px-5 py-3 text-sm">
                    <Link href={user ? '/' : '/login'} className="font-serif text-xl">
                        Read later
                    </Link>
                    <div className="flex items-center gap-4 text-stone-600">
                        <Link href="/guide" className="hover:text-stone-900">
                            Guide
                        </Link>
                        {user ? (
                            <Link href="/logout" method="delete" as="button" className="hover:text-stone-900">
                                Log out
                            </Link>
                        ) : (
                            <Link href="/login" className="hover:text-stone-900">
                                Log in
                            </Link>
                        )}
                    </div>
                </nav>
            </header>
            <main className="mx-auto max-w-3xl px-5 py-8">{children}</main>
        </div>
    );
}
