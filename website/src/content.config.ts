import { defineCollection } from 'astro:content'
import { z } from 'astro/zod'
import { docsLoader } from '@astrojs/starlight/loaders'
import { docsSchema } from '@astrojs/starlight/schema'

// Long reads and library pages carry what their front pages show about them, so a new
// article or category appears on /articles/ or /libraries/ (and the home page) by adding
// the file. See src/lib/sections.ts.
export const collections = {
  docs: defineCollection({
    loader: docsLoader(),
    schema: docsSchema({
      extend: z.object({
        read: z.object({
          order: z.number(),
          shelf: z.string(),
          // One or two sentences under the title.
          dek: z.string(),
          // The cover: lines of real output from the article's own runs, where it goes wrong.
          cover: z.string().default(''),
          // Planned and not written yet. The page exists, /articles/ lists it as coming, and
          // it stays off the home page, out of search and out of the sitemap.
          soon: z.boolean().default(false),
        }).optional(),
        library: z.object({
          order: z.number(),
          group: z.string(),
          // What the reader came to do.
          need: z.string(),
          // The libraries for this job. `at` is the heading of the comparison page that covers
          // one; a library we have listed but not run yet has its repository as `url` instead.
          libs: z.array(z.object({ name: z.string(), at: z.string().optional(), url: z.string().url().optional(), about: z.string() })).default([]),
        }).optional(),
        // A page about one library. `job` is the comparison page it belongs under, and `name`
        // matches its entry in that page's `library.libs`.
        lib: z.object({
          name: z.string(),
          job: z.string(),
          // The panel beside the page. Dated, because it goes stale.
          facts: z.object({
            what: z.string(), source: z.string(), repo: z.string(),
            version: z.string(), released: z.string(), licence: z.string(),
            advisories: z.string(), pushed: z.string(), checked: z.string(),
          }).optional(),
        }).optional(),
      }),
    }),
  }),
}
