// Starts Astro's dev server inside this process. The `astro dev` command detaches
// itself when its output is not a terminal, which makes process managers such as
// `concurrently` believe it finished and stop every other process.
import { dev } from 'astro';

const server = await dev({
    root: import.meta.dirname + '/..',
    server: { host: process.env.HOST ?? 'localhost', port: Number(process.env.PORT ?? 4321) },
});

for (const signal of ['SIGINT', 'SIGTERM']) {
    process.on(signal, () => void server.stop());
}
