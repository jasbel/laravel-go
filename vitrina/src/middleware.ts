import { defineMiddleware } from 'astro:middleware';
import { beautyPaths, generalOnly, isBeautySite, isPerfumesSite, perfumesPaths, perfumesUrl, resolveShop, within } from './lib/shop';

export const onRequest = defineMiddleware(async (context, next) => {
    // Los archivos de la vitrina no necesitan saber de qué marca son.
    if (context.url.pathname.startsWith('/_') || /\.[a-z0-9]+$/i.test(context.url.pathname)) {
        return next();
    }

    const { pathname, search, searchParams } = context.url;

    if (isPerfumesSite(context.url)) {
        context.locals.shop = null;
        context.locals.perfumes = true;

        if (pathname === '/') {
            return next(`/perfumes${search}`);
        }
        // El buscador y los enlaces viejos a «Todo» caen en el catálogo de perfumes.
        if (pathname === '/productos') {
            return context.redirect(`/perfumes${search}`, 302);
        }
        if (pathname === '/checkout' && searchParams.get('seccion') !== 'perfumes') {
            searchParams.set('seccion', 'perfumes');

            return context.redirect(`/checkout?${searchParams}`, 302);
        }

        return within(pathname, perfumesPaths) ? next() : context.redirect('/', 302);
    }

    // El salón tiene su propio dominio: solo atiende su catálogo y sus errores.
    if (isBeautySite(context.url)) {
        context.locals.shop = null;
        context.locals.perfumes = false;

        if (pathname === '/') {
            return next(`/belleza${search}`);
        }

        return within(pathname, beautyPaths) ? next() : context.redirect('/', 302);
    }

    const shop = await resolveShop(context.url);
    context.locals.shop = shop;
    context.locals.perfumes = false;

    // Juguetes, Bazar, perfumes y el salón son de la tienda general.
    if (shop && within(pathname, generalOnly)) {
        return context.redirect('/', 302);
    }

    // Los enlaces ya repartidos (acuerdos, fichas) siguen sirviendo desde el dominio nuevo.
    if (perfumesUrl && within(pathname, ['/perfumes'])) {
        return context.redirect(`${perfumesUrl}${pathname}${search}`, 302);
    }

    return next();
});
