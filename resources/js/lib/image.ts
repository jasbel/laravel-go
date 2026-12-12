const maxSide = 1600;
const quality = 0.8;
const alreadySmall = 400_000;

/**
 * Shrinks a photo inside the phone before it travels. A shot from a phone camera
 * weighs several megabytes, and most of the wait on mobile data is sending it.
 */
export async function shrink(file: File): Promise<File> {
    if (!file.type.startsWith('image/')) {
        return file;
    }

    try {
        const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
        const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height));
        if (scale === 1 && file.size <= alreadySmall) {
            bitmap.close();

            return file;
        }

        const canvas = document.createElement('canvas');
        canvas.width = Math.round(bitmap.width * scale);
        canvas.height = Math.round(bitmap.height * scale);

        const context = canvas.getContext('2d');
        if (!context) {
            bitmap.close();

            return file;
        }
        context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        bitmap.close();

        const shrunk = await encode(canvas);
        if (!shrunk || shrunk.size >= file.size) {
            return file;
        }

        return new File([shrunk], rename(file.name, shrunk.type), { type: shrunk.type });
    } catch {
        return file;
    }
}

function encode(canvas: HTMLCanvasElement): Promise<Blob | null> {
    return new Promise((resolve) => canvas.toBlob(resolve, 'image/webp', quality));
}

/** Lo que mide una foto dentro del catálogo, con holgura para imprimirlo. */
const printSide = 700;

/**
 * Baja una foto del catálogo y la devuelve como JPEG en un data URI, o null si
 * no se pudo. El PDF se escribe en el navegador y el motor solo lee JPEG y PNG,
 * mientras las fotos se guardan en WebP; de paso la foto baja al tamaño que el
 * catálogo imprime, que es lo que hace posible armarlo desde un teléfono.
 */
export async function printableImage(url: string): Promise<string | null> {
    try {
        const response = await fetch(url, { mode: 'cors' });
        if (!response.ok) {
            return null;
        }

        const bitmap = await createImageBitmap(await response.blob(), { imageOrientation: 'from-image' });
        const scale = Math.min(1, printSide / Math.max(bitmap.width, bitmap.height));

        const canvas = document.createElement('canvas');
        canvas.width = Math.round(bitmap.width * scale);
        canvas.height = Math.round(bitmap.height * scale);

        const context = canvas.getContext('2d');
        if (!context) {
            bitmap.close();

            return null;
        }

        // El JPEG no guarda transparencia: sin el fondo blanco, una foto
        // recortada saldría sobre negro.
        context.fillStyle = '#ffffff';
        context.fillRect(0, 0, canvas.width, canvas.height);
        context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        bitmap.close();

        return canvas.toDataURL('image/jpeg', quality);
    } catch {
        return null;
    }
}

/** Older phones hand back a JPEG even when asked for WebP, so the name follows the bytes. */
function rename(name: string, type: string): string {
    const extension = type === 'image/webp' ? 'webp' : type === 'image/png' ? 'png' : 'jpg';

    return `${name.replace(/\.[^.]+$/, '')}.${extension}`;
}
