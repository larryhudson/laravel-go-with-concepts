import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
        // Concept components use only their own folder and the shared ui/ layer,
        // and never talk to the server: pages compose concepts, as syncs/ does
        // in Go. ui/ knows nothing about concepts.
        overrides: [
            {
                files: ['resources/js/concepts/*/**', 'resources/js/ui/**'],
                rules: {
                    'no-restricted-imports': [
                        'error',
                        {
                            paths: [
                                {
                                    name: '@inertiajs/react',
                                    message: 'Concept and ui components are pure; the page calls the server.',
                                },
                            ],
                            patterns: [
                                {
                                    group: ['../**', '@/**', '!@/ui/**', '!@/types/generated'],
                                    message:
                                        'Concept components import only their own folder and @/ui; compose concepts in a page.',
                                },
                            ],
                        },
                    ],
                },
            },
        ],
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'resources/js/types/generated.ts'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
