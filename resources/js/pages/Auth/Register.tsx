import { Form, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

const fields = [
    { name: 'name', label: 'Name', type: 'text' },
    { name: 'email', label: 'Email', type: 'email' },
    { name: 'password', label: 'Password', type: 'password' },
    { name: 'password_confirmation', label: 'Confirm password', type: 'password' },
] as const;

export default function Register() {
    return (
        <AppLayout title="Create an account">
            <h1 className="mb-6 font-serif text-3xl">Create an account</h1>
            <Form action="/register" method="post" className="flex max-w-sm flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        {fields.map((field) => (
                            <label key={field.name} className="flex flex-col gap-1 text-sm">
                                {field.label}
                                <input
                                    name={field.name}
                                    type={field.type}
                                    className="rounded-md border border-stone-300 px-3 py-2"
                                />
                                {errors[field.name] && <span className="text-red-700">{errors[field.name]}</span>}
                            </label>
                        ))}
                        <button disabled={processing} className="rounded-md bg-stone-900 px-4 py-2 text-white">
                            Create account
                        </button>
                        <p className="text-sm text-stone-600">
                            Already have one?{' '}
                            <Link href="/login" className="underline">
                                Log in
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
