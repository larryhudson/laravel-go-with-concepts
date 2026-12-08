import { Form, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

export default function Login() {
    return (
        <AppLayout title="Log in">
            <h1 className="mb-6 font-serif text-3xl">Log in</h1>
            <Form action="/login" method="post" className="flex max-w-sm flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <label className="flex flex-col gap-1 text-sm">
                            Email
                            <input name="email" type="email" className="rounded-md border border-stone-300 px-3 py-2" />
                            {errors.email && <span className="text-red-700">{errors.email}</span>}
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Password
                            <input
                                name="password"
                                type="password"
                                className="rounded-md border border-stone-300 px-3 py-2"
                            />
                            {errors.password && <span className="text-red-700">{errors.password}</span>}
                        </label>
                        <label className="flex items-center gap-2 text-sm">
                            <input name="remember" type="checkbox" value="1" /> Remember me
                        </label>
                        <button disabled={processing} className="rounded-md bg-stone-900 px-4 py-2 text-white">
                            Log in
                        </button>
                        <p className="text-sm text-stone-600">
                            New here?{' '}
                            <Link href="/register" className="underline">
                                Create an account
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
