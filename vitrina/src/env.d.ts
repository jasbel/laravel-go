/// <reference types="astro/client" />

interface ImportMetaEnv {
    /**
     * Address of the Laravel Go app, for both the pages rendered on the server
     * and the browser. Empty means development, where the API shares this origin
     * through the dev server's proxy.
     */
    readonly PUBLIC_API_BASE_URL?: string;
    /** Name of the store shown in the header. */
    readonly PUBLIC_STORE_NAME?: string;
    /**
     * The store's WhatsApp number, in digits and with the country code
     * (59170712345). Empty hides every button that would write to the store.
     */
    readonly PUBLIC_STORE_WHATSAPP?: string;
    /** Optional social links shown in the footer and «Sobre nosotros» when set. */
    readonly PUBLIC_STORE_FACEBOOK?: string;
    readonly PUBLIC_STORE_TIKTOK?: string;
    readonly PUBLIC_STORE_INSTAGRAM?: string;
    /**
     * Solo para desarrollo: el dominio de la marca que se quiere ver
     * (nasdix.asbel.dev). En producción la marca sale del dominio de la visita.
     */
    readonly PUBLIC_SHOP_DOMAIN?: string;
    /** Dominio propio de la perfumería (https://perfumes.asbel.dev). Vacío, la muestra la tienda general. */
    readonly PUBLIC_PERFUMES_URL?: string;
    /**
     * Fuerza los datos de ejemplo del sitio del salón (src/lib/beauty-mock.ts) aunque
     * la API ya publique el catálogo. Activado en .env mientras la dueña no cargue
     * su catálogo real; se quita de .env y se vuelve a desplegar cuando esté listo.
     */
    readonly PUBLIC_BEAUTY_MOCK?: string;
}

declare namespace App {
    interface Locals {
        /** La marca del dominio de la visita; null es la tienda general. */
        shop: import('./lib/shop').Shop | null;
        /** La visita entró por el dominio de la perfumería. */
        perfumes: boolean;
    }
}
