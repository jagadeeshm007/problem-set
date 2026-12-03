// Build-time social preview images (1200×630 PNG) for every page: /og/<page id>.png
import { getCollection } from 'astro:content';
import { OGImageRoute } from 'astro-og-canvas';
import { sectionLabel } from '../../og/labels';

const entries = await getCollection('docs', (e) => e.id !== '404');
const pages = Object.fromEntries(entries.map((e) => [e.id || 'index', { id: e.id, ...e.data }]));

const clip = (s: string, n: number) => (s.length > n ? s.slice(0, n - 1).replace(/\s+\S*$/, '') + '…' : s);

export const { getStaticPaths, GET } = await OGImageRoute({
	pages,
	getImageOptions: (_path, page: (typeof pages)[string]) => ({
		title: clip(page.id === 'index' ? 'Learn engineering by making tests pass' : page.title, 90),
		description: `Problem Set  ·  ${sectionLabel(page.id)}\n${clip(page.description ?? '', 130)}`,
		logo: { path: './src/og/logo.png', size: [64] },
		bgGradient: [[250, 249, 245]],
		border: { color: [201, 100, 66], width: 18, side: 'inline-start' },
		padding: 72,
		font: {
			title: { families: ['Noto Serif'], weight: 'Medium', color: [31, 30, 29], size: 62, lineHeight: 1.15 },
			description: { families: ['Noto Sans'], weight: 'Normal', color: [94, 93, 89], size: 30, lineHeight: 1.45 },
		},
		fonts: ['./src/og/fonts/NotoSerif-Medium.ttf', './src/og/fonts/NotoSans-Regular.ttf'],
	}),
});
