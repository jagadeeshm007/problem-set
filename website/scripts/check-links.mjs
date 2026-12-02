// Fails the build if any internal link in dist/ points to a page or asset that doesn't exist.
import fs from 'node:fs';
import path from 'node:path';

const DIST = path.resolve('dist');
const BASE = '/problem-set';
const files = [];
(function walk(d) {
	for (const e of fs.readdirSync(d, { withFileTypes: true })) {
		const p = path.join(d, e.name);
		if (e.isDirectory()) walk(p);
		else if (p.endsWith('.html')) files.push(p);
	}
})(DIST);

const exists = (url) => {
	let p = decodeURI(url.split('#')[0].split('?')[0]).slice(BASE.length) || '/';
	const abs = path.join(DIST, p);
	return fs.existsSync(abs) && (fs.statSync(abs).isFile() || fs.existsSync(path.join(abs, 'index.html')));
};

const broken = [];
for (const f of files) {
	const html = fs.readFileSync(f, 'utf8');
	for (const [, url] of html.matchAll(/(?:href|src)="([^"]+)"/g)) {
		if (!url.startsWith(BASE + '/') && url !== BASE) {
			if (url.startsWith('/') && !url.startsWith('//')) broken.push(`${path.relative(DIST, f)} → ${url} (missing base path)`);
			continue;
		}
		if (!exists(url)) broken.push(`${path.relative(DIST, f)} → ${url}`);
	}
}
if (broken.length) {
	console.error(`check-links: ${broken.length} broken internal link(s):\n` + [...new Set(broken)].slice(0, 50).join('\n'));
	process.exit(1);
}
console.log(`check-links: ${files.length} pages, all internal links resolve`);
