import { defineCollection } from 'astro:content';
import { z } from 'astro/zod';
import { docsLoader } from '@astrojs/starlight/loaders';
import { docsSchema } from '@astrojs/starlight/schema';

export const collections = {
	docs: defineCollection({
		loader: docsLoader(),
		// lastReviewed: when the facts on a handbook page were last checked against their sources (YYYY-MM-DD)
		schema: docsSchema({ extend: z.object({ lastReviewed: z.string().optional() }) }),
	}),
};
