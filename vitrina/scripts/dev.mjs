// Starts Astro's dev server inside this process. The `astro dev` command detaches
// itself when its output is not a terminal, which makes process managers such as
// `concurrently` believe it finished and stop every other process.
import { dev } from 'astro';

// Escucha en todas las interfaces para poder abrir la tienda en el celular, que
// es como la ven los clientes. Astro imprime la dirección de la red al arrancar,
// y el nombre mDNS de la máquina (asbelmac.local) sirve igual cuando el router
// reparte otra IP. HOST=localhost lo encierra en la loopback.
const server = await dev({
    root: import.meta.dirname + '/..',
    server: { host: process.env.HOST ?? '0.0.0.0', port: Number(process.env.PORT ?? 4321) },
});

for (const signal of ['SIGINT', 'SIGTERM']) {
    process.on(signal, () => void server.stop());
}
