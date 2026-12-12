/**
 * Quita el fondo de la foto de una prenda, entera dentro del navegador: el
 * modelo corre en el teléfono del administrador, así que no hay servidor que
 * pagar ni foto que salga del aparato antes de que él la apruebe.
 *
 * Esta carpeta no sabe nada de Hilo y es lo que más adelante se publica como
 * paquete aparte. Entra un `File`, sale un `File`.
 */

import * as ort from 'onnxruntime-web/wasm';
import { compose, prepare } from './mask';
import { model, session, type Stage, type Watcher } from './model';

export type { Stage, Watcher };

/** Si el navegador tiene lo que el recorte necesita. Safari viejo no. */
export function supported(): boolean {
    return (
        typeof window !== 'undefined' &&
        typeof OffscreenCanvas !== 'undefined' &&
        typeof createImageBitmap === 'function' &&
        typeof WebAssembly === 'object'
    );
}

/**
 * Baja y arranca el modelo sin recortar nada. Sirve para que el primer recorte
 * no sea el que espera, cuando ya se sabe que el administrador va a usarlo.
 */
export async function warmUp(watch?: Watcher): Promise<void> {
    await session(watch);
    watch?.({ step: 'done' });
}

/** La misma foto con el fondo transparente, o un error si no se pudo. */
export async function cutout(file: File, watch?: Watcher): Promise<File> {
    if (!supported()) {
        throw new Error('Este navegador no puede quitar el fondo. Sube la foto tal como está.');
    }

    const runner = await session(watch);
    watch?.({ step: 'working' });

    const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
    try {
        const input = new ort.Tensor('float32', prepare(bitmap), [1, 3, model.side, model.side]);
        const read = await runner.run({ [model.input]: input });

        const mask = read[model.output]?.data;
        if (!(mask instanceof Float32Array)) {
            throw new Error('El modelo no devolvió un recorte que podamos usar.');
        }

        const cut = await compose(bitmap, mask);
        watch?.({ step: 'done' });

        return new File([cut], named(file.name), { type: 'image/png' });
    } finally {
        bitmap.close();
    }
}

function named(name: string): string {
    return `${name.replace(/\.[^.]+$/, '')}-sin-fondo.png`;
}
