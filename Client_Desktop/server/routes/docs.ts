export default defineEventHandler(async (event) => {
  const url = event.path

  // SPA fallback: /docs/faq → /docs/  /dev/architecture → /dev/  /dev/en/architecture → /dev/en/
  const match = url.match(/^\/(docs|dev)(\/en)?\/(.+)/)
  if (match && !match[3]!.includes('.')) {
    const base = '/' + match[1]! + (match[2] || '') + '/'
    if (url !== base) {
      await sendRedirect(event, base, 302)
    }
  }
})
