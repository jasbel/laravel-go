/**
 * El modelo que separa la prenda del fondo, y la sesión que lo corre.
 *
 * Todo pasa en el teléfono del administrador: el modelo se baja una vez, queda
 * en la caché del navegador y de ahí en adelante recortar no cuesta nada ni
 * necesita señal. Por eso el archivo vive en una ruta fija y no hasheada: una
 * ruta nueva en cada despliegue obligaría a bajarlo otra vez.
 */

import * as ort from 'onnxruntime-web/wasm';

/**
 * U²-Net «pequeño»: 4,5 MB contra los 176 MB del grande. Detecta el objeto
 * principal de la foto, que es justo lo que es una prenda colgada o extendida,
 * y en un teléfono tarda menos de un segundo. Modelos mejores existen —
 * BiRefNet recorta pelo y encaje— pero pesan 115 MB y tardan diez segundos, que
 * con datos móviles en Bolivia no es una opción.
 *
 * Cambiar de modelo es cambiar esta constante: el resto del recorte no sabe
 * cuál corre.
 */
export const model = {
    url: '/modelos/u2netp.onnx',
    /** Lo que el modelo espera ver, en píxeles. La foto se estira a este cuadrado. */
    side: 320,
    input: 'input.1',
    /** La primera salida es la predicción fusionada; las otras seis son parciales. */
    output: '1959',
    /** Lo que U²-Net aprendió sobre ImageNet, para centrar los colores. */
    mean: [0.485, 0.456, 0.406],
    deviation: [0.229, 0.224, 0.225],
} as const;

/** Lo que el recorte está haciendo, para contarlo en pantalla. */
export type Stage =
    | { step: 'downloading'; ratio: number }
    | { step: 'starting' }
    | { step: 'working' }
    | { step: 'done' };

export type Watcher = (stage: Stage) => void;

const cacheName = 'hilo-modelos-v1';

let starting: Promise<ort.InferenceSession> | null = null;

/**
 * La sesión del modelo, una sola por pestaña. Dos fotos seguidas comparten la
 * misma, y si la primera falla la siguiente vuelve a intentar desde cero.
 */
export function session(watch?: Watcher): Promise<ort.InferenceSession> {
    starting ??= start(watch).catch((failure: unknown) => {
        starting = null;

        throw failure;
    });

    return starting;
}

async function start(watch?: Watcher): Promise<ort.InferenceSession> {
    // El motor se sirve desde nuestro propio origen, igual que el modelo. En
    // desarrollo Vite lo serviría desde su puerto, y el worker que lo carga no
    // puede cruzar de origen. La ruta además viaja al worker como texto: un URL
    // no se puede clonar entre hilos.
    // Absoluta a propósito: la biblioteca la resuelve contra el módulo, que en
    // desarrollo sirve Vite desde otro puerto.
    ort.env.wasm.wasmPaths = `${window.location.origin}/ort/`;
    // Los hilos necesitan SharedArrayBuffer, que pide cabeceras COOP/COEP que el
    // panel no manda. Pedir uno solo evita que la biblioteca lo intente y falle.
    ort.env.wasm.numThreads = 1;
    // Sin worker aparte: en desarrollo el módulo lo sirve Vite desde su propio
    // puerto, y un worker no se puede crear cruzando de origen. La inferencia
    // tarda alrededor de un segundo y la pantalla la cubre mientras tanto.
    ort.env.wasm.proxy = false;

    const weights = await download(watch);
    watch?.({ step: 'starting' });

    return ort.InferenceSession.create(weights, { executionProviders: ['wasm'], graphOptimizationLevel: 'all' });
}

/** Baja los pesos contando el avance, y los deja en la caché para la próxima vez. */
async function download(watch?: Watcher): Promise<ArrayBuffer> {
    const cache = await caches.open(cacheName).catch(() => null);

    const stored = await cache?.match(model.url);
    if (stored) {
        return stored.arrayBuffer();
    }

    const response = await fetch(model.url);
    if (!response.ok) {
        throw new Error('No se pudo bajar el modelo que quita el fondo.');
    }

    const weights = await counted(response, watch);
    await cache?.put(model.url, new Response(weights, { headers: response.headers })).catch(() => undefined);

    return weights;
}

/**
 * Lee la respuesta contando los bytes. Sin esto el administrador vería la
 * pantalla quieta durante los cuatro megas y medio del primer recorte.
 */
async function counted(response: Response, watch?: Watcher): Promise<ArrayBuffer> {
    const total = Number(response.headers.get('Content-Length') ?? 0);
    if (!watch || !response.body || total === 0) {
        return response.arrayBuffer();
    }

    const reader = response.body.getReader();
    const parts: Uint8Array[] = [];
    let read = 0;

    for (;;) {
        const { done, value } = await reader.read();
        if (done) {
            break;
        }

        parts.push(value);
        read += value.length;
        watch({ step: 'downloading', ratio: Math.min(1, read / total) });
    }

    const weights = new Uint8Array(read);
    let at = 0;
    for (const part of parts) {
        weights.set(part, at);
        at += part.length;
    }

    return weights.buffer;
}
