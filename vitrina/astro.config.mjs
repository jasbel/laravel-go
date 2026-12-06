// @ts-check
import node from '@astrojs/node';
import react from '@astrojs/react';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'astro/config';

// https://astro.build/config
export default defineConfig({
    // Every page reads the catalog or an order when it is requested.
    output: 'server',
    integrations: [react()],
    adapter: node({ mode: 'standalone' }),
    vite: {
        plugins: [tailwindcss()],
        // While developing, the browser talks to this origin alone: /api and /storage
        // are forwarded to the Laravel Go app, as a reverse proxy would in production.
        server: {
            proxy: {
                '/api': process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8000',
                '/storage': process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8000',
            },
        },
    },
});
