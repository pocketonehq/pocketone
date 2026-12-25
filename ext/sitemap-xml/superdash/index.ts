import settings from 'settings'

const { load, post } = settings('sitemap-xml')

export default {
  load: (ctx) => {
    const file = ctx.pb().send('/api/_ext/sitemap-xml/file', {}) // first: the settings say whether the app has its own
    return { ...load(ctx), file }
  },
  post,
} satisfies pages.Handlers
