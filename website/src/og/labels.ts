// Human-readable "where am I" label for a docs entry id, used on social preview cards.
const HANDBOOK: Record<string, string> = {
	profession: 'The profession', sdlc: 'Modern SDLC', project: 'A project, end to end', docs: 'Requirements & design docs',
	architecture: 'Architecture', practices: 'Engineering practices', distributed: 'Distributed systems', scale: 'Scale',
	reliability: 'Reliability & on-call', security: 'Security & data', references: 'References',
};
const STORIES: Record<string, string> = {
	data: 'Data & distributed systems', infra: 'Infrastructure & reliability', ai: 'AI & machine learning', tools: 'Developer tools & the web',
};
const TRACKS: Record<string, string> = {
	go: 'Go', devops: 'DevOps & SRE', genai: 'GenAI', react: 'React', judgment: 'Judgment',
	'system-design': 'System design', claude: 'AI-assisted coding', capstone: 'Capstone',
};

export function sectionLabel(id: string): string {
	const [top, sub] = id.split('/');
	if (top === 'handbook') return sub && HANDBOOK[sub] ? `Handbook · ${HANDBOOK[sub]}` : 'Engineering handbook';
	if (top === 'stories') return sub && STORIES[sub] ? `Innovation story · ${STORIES[sub]}` : 'Innovation stories';
	if (top === 'problems') return `Practice · ${TRACKS[sub] ?? 'Problems'}`;
	if (top === 'start-here') return 'Start here';
	if (top === 'community') return 'Community';
	return 'Free engineering handbook + 90+ problems';
}

/** Path of the generated preview image for an entry, relative to the site base. */
export const ogImagePath = (id: string) => `og/${id || 'index'}.png`;
