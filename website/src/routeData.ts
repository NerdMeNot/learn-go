// Long reads, Libraries and Go with AI are sections of their own, so the course sidebar leaves them out.
// A long read has no sidebar at all, and a library page's sidebar is just the libraries.
// Previous/next follow whichever sidebar the page ends up with.
import { defineRouteMiddleware } from '@astrojs/starlight/route-data'
import { BANNERS } from './lib/banners'

type Item = App.Locals['starlightRoute']['sidebar'][number]
type Link = Extract<Item, { type: 'link' }>
const OWN = ['Long reads', 'Libraries', 'Go with AI']
const flatten = (items: Item[]): Link[] => items.flatMap(i => (i.type === 'group' ? flatten(i.entries) : [i]))

export const onRequest = defineRouteMiddleware(context => {
  const route = context.locals.starlightRoute
  const path = context.url.pathname

  // A long read with a banner shares that picture, not the site's card.
  const slug = route.entry.id.replace(/^articles\//, '')
  if (BANNERS[slug]) {
    for (const { tag, attrs } of route.head) {
      if (tag === 'meta' && attrs && (attrs.property === 'og:image' || attrs.name === 'twitter:image'))
        attrs.content = new URL(`/banners/${slug}-card.jpg`, context.site).href
    }
  }
  const libraries = route.sidebar.find(i => i.type === 'group' && i.label === 'Libraries')
  if (path.startsWith('/articles/')) {
    route.hasSidebar = false
    route.sidebar = []
  } else if (path.startsWith('/libraries/') && libraries?.type === 'group') {
    route.sidebar = libraries.entries
  } else if (path.startsWith('/ai/')) {
    const ai = route.sidebar.find(i => i.type === 'group' && i.label === 'Go with AI')
    route.sidebar = ai?.type === 'group' ? ai.entries : []
    route.hasSidebar &&= route.sidebar.length > 0
  } else {
    route.sidebar = route.sidebar.filter(i => !(i.type === 'group' && OWN.includes(i.label)))
  }
  const links = flatten(route.sidebar)
  const at = links.findIndex(l => l.isCurrent)
  route.pagination = at < 0 ? { prev: undefined, next: undefined } : { prev: links[at - 1], next: links[at + 1] }
})
