import { defineMiddleware } from 'astro:middleware';
import { generalOnly, resolveShop } from './lib/shop';

export const onRequest = defineMiddleware(async (context, next) => {
    // Los archivos de la vitrina no necesitan saber de qué marca son.
    if (context.url.pathname.startsWith('/_') || /\.[a-z0-9]+$/i.test(context.url.pathname)) {
        return next();
    }

    const shop = await resolveShop(context.url);
    context.locals.shop = shop;

    // Juguetes, Bazar, perfumes y el salón son de la tienda general.
    if (
        shop &&
        generalOnly.some((path) => context.url.pathname === path || context.url.pathname.startsWith(`${path}/`))
    ) {
        return context.redirect('/', 302);
    }

    return next();
});
