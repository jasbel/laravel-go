import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'vitrina/**', '.claude/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'vitrina/**', '.claude/**'],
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
    // El recortador de fondos ya viene empaquetado y carga su propio `.wasm` y su
    // worker. Pasarlo por el optimizador de dependencias lo reescribe a medias y
    // en desarrollo aborta la primera vez que se usa.
    optimizeDeps: { exclude: ['onnxruntime-web'] },
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
