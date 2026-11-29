// В карте сайта только индексируемые страницы: личные экраны закрыты noindex.
const LOCALES = ['ru', 'en', 'es', 'pt', 'fr', 'de', 'it', 'pl', 'tr', 'ar']

export default defineEventHandler((event) => {
  const PAGES = useRuntimeConfig(event).sitemapPages as string[]
  const siteUrl = (process.env.NUXT_PUBLIC_SITE_URL || 'https://vsluh.club').replace(/\/$/, '')
  // Адреса байт в байт совпадают с canonical страниц: русский без префикса, без слэша на конце.
  const href = (code: string, page: string) =>
    `${siteUrl}${code === 'ru' ? '' : `/${code}`}${page === '/' ? '' : page}`
  const lastmod = new Date().toISOString().slice(0, 10)
  const urls = PAGES.flatMap((page) => {
    const alternates = [
      ...LOCALES.map(
        (code) => `    <xhtml:link rel="alternate" hreflang="${code}" href="${href(code, page)}"/>`,
      ),
      `    <xhtml:link rel="alternate" hreflang="x-default" href="${href('ru', page)}"/>`,
    ].join('\n')
    return LOCALES.map(
      (code) =>
        `  <url>\n    <loc>${href(code, page)}</loc>\n    <lastmod>${lastmod}</lastmod>\n${alternates}\n  </url>`,
    )
  }).join('\n')

  setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n${urls}\n</urlset>\n`
})
