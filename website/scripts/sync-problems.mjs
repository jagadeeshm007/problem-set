// Generates src/content/docs/problems/** from the repo's tracks, so problem specs have one source of truth.
// Copies ONLY markdown docs (READMEs, question.md, guides). Never copies src/ code: no solutions on the site.
// Links to code/tests become GitHub URLs; links between docs become site links.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const OUT = path.resolve(ROOT, 'website/src/content/docs/problems');
const REPO = 'https://github.com/jagadeeshm007/problem-set';
const BASE = '/problem-set';

const TRACKS = [
	{ dir: 'goLang', slug: 'go', extra: ['INTERVIEW.md'] },
	{ dir: 'devops', slug: 'devops', extra: ['INTERVIEW.md'] },
	{ dir: 'GenAI', slug: 'genai', extra: ['INTERVIEW.md'] },
	{ dir: 'react', slug: 'react', extra: ['INTERVIEW.md'] },
	{ dir: 'judgment', slug: 'judgment', extra: [] },
	{ dir: 'system-design', slug: 'system-design', extra: ['TEMPLATE.md', 'RUBRIC.md'] },
	{ dir: 'claude', slug: 'claude', extra: ['GUIDE.md', 'INTERVIEW.md'] },
	{ dir: 'capstone', slug: 'capstone', extra: ['WRITING.md'] },
];

// repo-relative path of a doc → site URL (only for docs we publish)
const published = new Map();
const plan = [];
for (const t of TRACKS) {
	const tdir = path.join(ROOT, t.dir);
	plan.push({ src: `${t.dir}/README.md`, out: `${t.slug}/index.md`, order: 0, label: 'Overview' });
	published.set(`${t.dir}/README.md`, `${BASE}/problems/${t.slug}/`);
	t.extra.forEach((f, i) => {
		const name = f.replace('.md', '').toLowerCase();
		plan.push({ src: `${t.dir}/${f}`, out: `${t.slug}/${name}.md`, order: 1 + i, label: null });
		published.set(`${t.dir}/${f}`, `${BASE}/problems/${t.slug}/${name}/`);
	});
	const probs = fs.readdirSync(tdir).filter((d) => /^problem_\d+$/.test(d)).sort((a, b) => +a.split('_')[1] - +b.split('_')[1]);
	for (const p of probs) {
		const n = +p.split('_')[1];
		if (!fs.existsSync(path.join(tdir, p, 'question.md'))) continue;
		plan.push({ src: `${t.dir}/${p}/question.md`, out: `${t.slug}/problem-${n}.md`, order: 10 + n, n });
		published.set(`${t.dir}/${p}/question.md`, `${BASE}/problems/${t.slug}/problem-${n}/`);
		published.set(`${t.dir}/${p}/README.md`, `${BASE}/problems/${t.slug}/problem-${n}/`);
		published.set(`${t.dir}/${p}`, `${BASE}/problems/${t.slug}/problem-${n}/`);
	}
}
for (const f of ['CONTRIBUTING.md', 'SKILLS_ROADMAP.md']) published.set(f, null); // linked to GitHub

const yaml = (s) => JSON.stringify(s); // JSON strings are valid YAML scalars

function plainText(md) {
	return md
		.replace(/`([^`]*)`/g, '$1')
		.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
		.replace(/[*_>#]/g, '')
		.replace(/\s+/g, ' ')
		.trim();
}

function rewriteLinks(body, srcRel) {
	const srcDir = path.posix.dirname(srcRel);
	return body.replace(/(!?)\[([^\]]*)\]\(([^)\s]+)(\s+"[^"]*")?\)/g, (m, bang, text, href, title = '') => {
		if (/^(https?:|mailto:|#)/.test(href)) return m;
		const [p, hash = ''] = href.split('#');
		const rel = path.posix.normalize(path.posix.join(srcDir, p)).replace(/\/$/, '');
		const anchor = hash ? `#${hash}` : '';
		if (published.has(rel) && published.get(rel)) return `${bang}[${text}](${published.get(rel)}${anchor}${title})`;
		const abs = path.join(ROOT, rel);
		const kind = fs.existsSync(abs) && fs.statSync(abs).isDirectory() ? 'tree' : 'blob';
		return `${bang}[${text}](${REPO}/${kind}/main/${rel}${anchor}${title})`;
	});
}

// Bare <word> outside code would be swallowed as an HTML tag by the markdown renderer; escape it.
function escapeAngles(body) {
	const known = /^(\/?)(details|summary|br|kbd|sub|sup|b|i|em|strong|code|pre|a|img|p|ul|ol|li|table|tr|td|th)\b/i;
	const parts = body.split(/(```[\s\S]*?```|`[^`\n]*`)/g);
	return parts
		.map((part, i) => (i % 2 ? part : part.replace(/<([^<>\n]+)>/g, (m, inner) => (known.test(inner) || inner.startsWith('!--') ? m : `&lt;${inner}&gt;`))))
		.join('');
}

fs.rmSync(OUT, { recursive: true, force: true });
let count = 0;
for (const item of plan) {
	const raw = fs.readFileSync(path.join(ROOT, item.src), 'utf8');
	const h1 = raw.match(/^#\s+(.+)$/m);
	const title = (h1 ? h1[1] : path.basename(item.src, '.md')).replace(/\s+$/, '');
	let body = h1 ? raw.replace(h1[0], '') : raw;
	const firstPara = body
		.split(/\n\s*\n/)
		.map((b) => b.trim())
		.find((b) => b && !b.startsWith('#') && !b.startsWith('|') && !b.startsWith('<') && !b.startsWith('```'));
	let description = plainText(firstPara || title);
	if (description.length > 158) description = description.slice(0, 155).replace(/\s\S*$/, '') + '…';
	let label = item.label;
	if (item.n !== undefined) {
		const short = title.replace(/^(Problem|Lab|Design)\s+\d+\s*[—-]\s*/, '').replace(/^(Review|Debug) drill\s*[—-]\s*/, '$1: ');
		label = `${item.n}. ${short.length > 46 ? short.slice(0, 44).replace(/\s\S*$/, '') + '…' : short}`;
	}
	body = escapeAngles(rewriteLinks(body, item.src));
	const editUrl = `${REPO}/edit/main/${item.src}`;
	const fm = [
		'---',
		`title: ${yaml(title)}`,
		`description: ${yaml(description)}`,
		`editUrl: ${yaml(editUrl)}`,
		'sidebar:',
		`  order: ${item.order}`,
		...(label ? [`  label: ${yaml(label)}`] : []),
		'---',
		'',
		`> Source: [\`${item.src}\`](${REPO}/blob/main/${item.src}) · solve it in the repo: \`make test\` runs the tests.`,
		'',
	].join('\n');
	const out = path.join(OUT, item.out);
	fs.mkdirSync(path.dirname(out), { recursive: true });
	fs.writeFileSync(out, fm + '\n' + body.replace(/^\s+/, ''));
	count++;
}
console.log(`sync-problems: wrote ${count} pages to ${path.relative(ROOT, OUT)}`);
