// @ts-check
import cloudflare from '@astrojs/cloudflare';
import react from '@astrojs/react';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'astro/config';

// https://astro.build/config
export default defineConfig({
    // Every page reads the catalog or an order when it is requested, and the
    // storefront runs on Cloudflare while the API answers from its own host.
    output: 'server',
    integrations: [react()],
    adapter: cloudflare({ imageService: 'compile' }),
    // The storefront keeps nothing of its own between requests: the customer's
    // session is a cookie of the API's host. Saying so here spares the Worker the
    // KV namespace the adapter would otherwise bind for Astro's sessions.
    session: false,
    vite: {
        plugins: [tailwindcss()],
        // While developing, the browser talks to this origin alone: /api and /storage
        // are forwarded to the Laravel Go app, as its own host does in production.
        // Same origin here means the session cookie needs no CORS to travel.
        server: {
            proxy: {
                '/api': process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8000',
                '/storage': process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8000',
            },
            // Vite solo admite por omisión las direcciones numéricas y localhost,
            // y a cualquier otro nombre le contesta «Blocked request». El punto
            // de delante abre todo el dominio: así el celular entra por el nombre
            // mDNS de la máquina (asbelmac.local) y no por la IP del día.
            allowedHosts: ['.local'],
        },
    },
});
