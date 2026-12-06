/// <reference types="astro/client" />

interface ImportMetaEnv {
    /** Address of the Laravel Go app that the pages call from the server. */
    readonly API_BASE_URL?: string;
    /** Address the browser uses for the API and its files; empty means this same origin. */
    readonly PUBLIC_API_BASE_URL?: string;
    /** Name of the store shown in the header. */
    readonly PUBLIC_STORE_NAME?: string;
}
