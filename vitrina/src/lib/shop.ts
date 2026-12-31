import { api } from './api';

/** La marca que atiende el dominio por el que entró el cliente. */
export type Shop = {
    name: string;
    slug: string;
    domain: string;
    tagline: string | null;
    logo: string | null;
    accent_color: string | null;
    dark_color: string | null;
};

// Una sola vitrina sirve a todas las marcas: el dominio decide cuál. La marca
// se pregunta una vez por minuto y por dominio, no en cada página.
const remembered = new Map<string, { shop: Shop | null; until: number }>();
const lifetime = 60_000;

/**
 * El dominio con el que se pregunta por la marca. PUBLIC_SHOP_DOMAIN lo fija en
 * desarrollo, donde todo entra por localhost: así se prueba nasdix sin DNS.
 */
export function shopDomain(url: URL): string {
    return import.meta.env.PUBLIC_SHOP_DOMAIN || url.hostname;
}

export async function resolveShop(url: URL): Promise<Shop | null> {
    const domain = shopDomain(url);
    const cached = remembered.get(domain);
    if (cached && cached.until > Date.now()) {
        return cached.shop;
    }

    try {
        const { shop } = await api<{ shop: Shop | null }>(`/api/shop?shop=${encodeURIComponent(domain)}`);
        remembered.set(domain, { shop, until: Date.now() + lifetime });

        return shop;
    } catch {
        // Sin API la página fallará por su cuenta; la tienda general es el
        // disfraz más seguro mientras tanto.
        return cached?.shop ?? null;
    }
}

/** Agrega a una consulta del catálogo la marca de la tienda, si la hay. */
export function inShop(path: string, shop: Shop | null): string {
    if (!shop) {
        return path;
    }

    return `${path}${path.includes('?') ? '&' : '?'}shop=${encodeURIComponent(shop.domain)}`;
}

/** Las secciones que una tienda de marca no tiene: son de la tienda general. */
export const generalOnly = ['/juguetes', '/bazar', '/perfumes', '/salon', '/belleza'];

/**
 * La perfumería vive en su propio dominio (perfumes.asbel.dev), servida por esta
 * misma vitrina. En desarrollo se entra por perfumes.localhost.
 */
export function isPerfumesSite(url: URL): boolean {
    return shopDomain(url).startsWith('perfumes.');
}

/**
 * Adónde se mudó la perfumería. Vacío, la tienda general la sigue mostrando ella
 * misma, que es lo cómodo en desarrollo.
 */
export const perfumesUrl = (import.meta.env.PUBLIC_PERFUMES_URL ?? '').replace(/\/$/, '');

/** Lo único que atiende el dominio de la perfumería: sus páginas, la compra y la cuenta. */
export const perfumesPaths = ['/perfumes', '/carrito', '/checkout', '/pago', '/pedidos', '/cuenta', '/404', '/503'];

/**
 * El salón de belleza también vive en su propio dominio
 * (marielbeautyhousemakeup.asbel.dev), servido por esta misma vitrina.
 * En desarrollo se entra por marielbeautyhousemakeup.localhost.
 */
export function isBeautySite(url: URL): boolean {
    return shopDomain(url).startsWith('marielbeautyhousemakeup.');
}

/** Lo único que atiende el dominio del salón: su catálogo y las páginas de error. */
export const beautyPaths = ['/belleza', '/404', '/503'];

export function within(pathname: string, paths: string[]): boolean {
    return paths.some((path) => pathname === path || pathname.startsWith(`${path}/`));
}
