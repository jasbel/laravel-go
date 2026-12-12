/**
 * Las dos mitades del recorte que no son el modelo: preparar la foto para que
 * él la entienda, y volver su respuesta en una imagen con fondo transparente.
 */

import { model } from './model';

/** Lo que mide el recorte terminado, igual que el resto de las fotos del panel. */
const maxSide = 1600;

/** La foto estirada al cuadrado que el modelo espera, con los colores centrados. */
export function prepare(bitmap: ImageBitmap): Float32Array {
    const { side, mean, deviation } = model;
    const canvas = new OffscreenCanvas(side, side);
    const context = canvas.getContext('2d');
    if (!context) {
        throw new Error('Este navegador no puede preparar la foto.');
    }

    context.drawImage(bitmap, 0, 0, side, side);
    const pixels = context.getImageData(0, 0, side, side).data;

    // U²-Net divide por el píxel más brillante en vez de por 255, que es lo que
    // le da el mismo contraste a una foto a la sombra y a una al sol.
    let brightest = 0;
    for (let at = 0; at < pixels.length; at += 4) {
        brightest = Math.max(brightest, pixels[at], pixels[at + 1], pixels[at + 2]);
    }
    const peak = brightest === 0 ? 255 : brightest;

    // Los tres colores van en planos separados, no entreverados como en el canvas.
    const plane = side * side;
    const prepared = new Float32Array(3 * plane);
    for (let pixel = 0; pixel < plane; pixel++) {
        for (let color = 0; color < 3; color++) {
            prepared[color * plane + pixel] = (pixels[pixel * 4 + color] / peak - mean[color]) / deviation[color];
        }
    }

    return prepared;
}

/**
 * La foto original con el fondo borrado, en PNG porque es el único formato que
 * todo teléfono escribe con transparencia.
 */
export async function compose(bitmap: ImageBitmap, mask: Float32Array): Promise<Blob> {
    const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height));
    const width = Math.max(1, Math.round(bitmap.width * scale));
    const height = Math.max(1, Math.round(bitmap.height * scale));

    const canvas = new OffscreenCanvas(width, height);
    const context = canvas.getContext('2d');
    if (!context) {
        throw new Error('Este navegador no puede armar el recorte.');
    }

    context.drawImage(bitmap, 0, 0, width, height);
    const photo = context.getImageData(0, 0, width, height);

    const alpha = await stretched(mask, width, height);
    for (let pixel = 0; pixel < width * height; pixel++) {
        photo.data[pixel * 4 + 3] = alpha[pixel * 4];
    }
    context.putImageData(photo, 0, 0);

    return canvas.convertToBlob({ type: 'image/png' });
}

/**
 * La máscara del tamaño del modelo llevada al de la foto. El estirón lo hace el
 * navegador, que suaviza el borde mejor y más rápido que recorrerlo a mano.
 */
async function stretched(mask: Float32Array, width: number, height: number): Promise<Uint8ClampedArray> {
    const { side } = model;

    let lowest = Infinity;
    let highest = -Infinity;
    for (const value of mask) {
        lowest = Math.min(lowest, value);
        highest = Math.max(highest, value);
    }
    const span = highest - lowest || 1;

    const small = new ImageData(side, side);
    for (let pixel = 0; pixel < side * side; pixel++) {
        const shade = Math.round(firm((mask[pixel] - lowest) / span) * 255);
        small.data[pixel * 4] = shade;
        small.data[pixel * 4 + 1] = shade;
        small.data[pixel * 4 + 2] = shade;
        small.data[pixel * 4 + 3] = 255;
    }

    const canvas = new OffscreenCanvas(width, height);
    const context = canvas.getContext('2d');
    if (!context) {
        throw new Error('Este navegador no puede armar el recorte.');
    }

    context.imageSmoothingQuality = 'high';
    context.drawImage(await createImageBitmap(small), 0, 0, width, height);

    return context.getImageData(0, 0, width, height).data;
}

/**
 * Endurece la máscara sin cerrarla del todo: lo que el modelo dio por casi
 * seguro queda opaco o transparente, y el borde sigue degradado para que la
 * prenda no salga con filo de tijera.
 */
function firm(value: number): number {
    return Math.min(1, Math.max(0, (value - 0.5) * 1.4 + 0.5));
}
