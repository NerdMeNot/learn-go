// Which of the four front doors a page is behind. The home page is behind none; everything
// that isn't a long read, a library or Go with AI is part of the course.
export const sectionOf = (path: string) =>
  path.startsWith('/articles/') ? 'reads' : path.startsWith('/libraries/') ? 'libraries' : path.startsWith('/ai/') ? 'ai' : path === '/' ? '' : 'learn'
