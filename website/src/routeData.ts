// Per-page social preview image: replaces the site-wide default with /og/<page id>.png.
import { defineRouteMiddleware } from '@astrojs/starlight/route-data';
import { ogImagePath } from './og/labels';

export const onRequest = defineRouteMiddleware((context) => {
	const { entry, head } = context.locals.starlightRoute;
	const image = new URL(`${import.meta.env.BASE_URL.replace(/\/?$/, '/')}${ogImagePath(entry.id)}`, context.site).href;
	head.push(
		{ tag: 'meta', attrs: { property: 'og:image', content: image } },
		{ tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
		{ tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
		{ tag: 'meta', attrs: { property: 'og:image:alt', content: entry.data.title } },
		{ tag: 'meta', attrs: { name: 'twitter:image', content: image } },
	);
});
