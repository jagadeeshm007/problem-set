// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import mermaid from 'astro-mermaid';

const SITE = 'https://jagadeeshm007.github.io';
const BASE = '/problem-set';
const REPO = 'https://github.com/jagadeeshm007/problem-set';

// Starlight ≥0.39: a labelled group wraps an autogenerate item.
const group = (label, directory, collapsed = true) => ({ label, collapsed, items: [{ autogenerate: { directory } }] });
const track = (label, dir) => group(label, `problems/${dir}`);

export default defineConfig({
	site: SITE,
	base: BASE,
	trailingSlash: 'always',
	integrations: [
		// Must come before starlight so ```mermaid blocks aren't turned into code blocks. Renders client-side,
		// switching light/dark with the site theme.
		mermaid({
			// 'base' is the only Mermaid theme that takes custom colours. These are the site's light palette;
			// dark mode is restyled in custom.css from the same Starlight colour variables (no re-render needed).
			theme: 'base',
			autoTheme: false,
			enableLog: false,
			mermaidConfig: {
				themeVariables: {
					fontFamily: "ui-sans-serif, system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif",
					fontSize: '15px',
					background: '#faf9f5',
					primaryColor: '#f5e6df',
					primaryBorderColor: '#c96442',
					primaryTextColor: '#1f1e1d',
					secondaryColor: '#ede9de',
					tertiaryColor: '#f5f3ec',
					lineColor: '#87867f',
					textColor: '#1f1e1d',
					clusterBkg: '#f5f3ec',
					clusterBorder: '#d9d6cb',
					edgeLabelBackground: '#faf9f5',
					noteBkgColor: '#f5f3ec',
					noteBorderColor: '#d9d6cb',
					noteTextColor: '#1f1e1d',
					actorBkg: '#f5e6df',
					actorBorder: '#c96442',
					actorTextColor: '#1f1e1d',
					signalColor: '#5e5d59',
					signalTextColor: '#1f1e1d',
					git0: '#c96442',
					git1: '#5e5d59',
					gitBranchLabel0: '#ffffff',
					gitBranchLabel1: '#ffffff',
				},
			},
		}),
		starlight({
			title: 'Problem Set',
			description:
				'Free, open-source engineering handbook and 90+ test-driven problems: Go, DevOps/SRE, GenAI, system design, distributed systems, SDLC, code review and AI-assisted coding.',
			logo: { src: './src/assets/logo.svg', alt: 'Problem Set' },
			favicon: '/favicon.svg',
			social: [{ icon: 'github', label: 'GitHub', href: REPO }],
			editLink: { baseUrl: `${REPO}/edit/main/website/` },
			lastUpdated: true,
			customCss: ['./src/styles/custom.css'],
			components: { Footer: './src/components/Footer.astro' },
			head: [
				{ tag: 'meta', attrs: { property: 'og:image', content: `${SITE}${BASE}/og.png` } },
				{ tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
				{ tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
				{ tag: 'meta', attrs: { name: 'twitter:image', content: `${SITE}${BASE}/og.png` } },
				{ tag: 'meta', attrs: { name: 'theme-color', content: '#faf9f5', media: '(prefers-color-scheme: light)' } },
				{ tag: 'meta', attrs: { name: 'theme-color', content: '#1f1e1d', media: '(prefers-color-scheme: dark)' } },
				{
					tag: 'script',
					attrs: { type: 'application/ld+json' },
					content: JSON.stringify({
						'@context': 'https://schema.org',
						'@graph': [
							{ '@type': 'WebSite', name: 'Problem Set', url: `${SITE}${BASE}/` },
							{
								'@type': 'Course',
								name: 'Software engineering handbook and practice problems',
								description:
									'Self-paced handbook (SDLC, architecture, distributed systems, reliability, AI-assisted development) with 90+ test-driven problems.',
								provider: { '@type': 'Person', name: 'jagadeeshm007', url: 'https://github.com/jagadeeshm007' },
								isAccessibleForFree: true,
								inLanguage: 'en',
								hasCourseInstance: { '@type': 'CourseInstance', courseMode: 'online', courseWorkload: 'PT3H' },
								offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD', category: 'Free' },
							},
						],
					}),
				},
			],
			sidebar: [
				group('Start here', 'start-here', false),
				{
					label: 'Handbook',
					items: [
						group('1 · The profession', 'handbook/profession'),
						group('2 · Modern SDLC', 'handbook/sdlc'),
						group('3 · A project, end to end', 'handbook/project'),
						group('4 · Requirements & design docs', 'handbook/docs'),
						group('5 · Architecture', 'handbook/architecture'),
						group('6 · Engineering practices', 'handbook/practices'),
						group('7 · Distributed systems', 'handbook/distributed'),
						group('8 · Scale', 'handbook/scale'),
						group('9 · Reliability & on-call', 'handbook/reliability'),
						group('10 · Security & data', 'handbook/security'),
						group('11 · References', 'handbook/references'),
					],
				},
				{
					label: 'Innovation stories',
					collapsed: true,
					items: [
						{ label: 'Timeline', slug: 'stories' },
						group('Data & distributed systems', 'stories/data'),
						group('Infrastructure & reliability', 'stories/infra'),
						group('AI & machine learning', 'stories/ai'),
						group('Developer tools & the web', 'stories/tools'),
					],
				},
				{
					label: 'Problems',
					items: [
						track('Go', 'go'),
						track('DevOps & SRE', 'devops'),
						track('GenAI', 'genai'),
						track('React', 'react'),
						track('Judgment', 'judgment'),
						track('System design', 'system-design'),
						track('AI-assisted coding', 'claude'),
						track('Capstone', 'capstone'),
					],
				},
				group('Community', 'community', false),
			],
		}),
	],
});
