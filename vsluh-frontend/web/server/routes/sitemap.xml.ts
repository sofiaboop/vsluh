// В карте сайта только индексируемые страницы: личные экраны закрыты noindex.
const LOCALES = ['ru', 'en', 'es', 'pt', 'fr', 'de', 'it', 'pl', 'tr', 'ar']
const LANGUAGE: Record<string, string> = { pt: 'pt-BR' }

export default defineEventHandler((event) => {
  const siteUrl = (process.env.NUXT_PUBLIC_SITE_URL || 'https://vsluh.club').replace(/\/$/, '')
  const href = (code: string) => (code === 'ru' ? `${siteUrl}/` : `${siteUrl}/${code}`)
  const alternates = [
    ...LOCALES.map(
      (code) =>
        `    <xhtml:link rel="alternate" hreflang="${LANGUAGE[code] ?? code}" href="${href(code)}"/>`,
    ),
    `    <xhtml:link rel="alternate" hreflang="x-default" href="${href('ru')}"/>`,
  ].join('\n')
  const lastmod = new Date().toISOString().slice(0, 10)
  const urls = LOCALES.map(
    (code) =>
      `  <url>\n    <loc>${href(code)}</loc>\n    <lastmod>${lastmod}</lastmod>\n${alternates}\n  </url>`,
  ).join('\n')

  setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n${urls}\n</urlset>\n`
})
