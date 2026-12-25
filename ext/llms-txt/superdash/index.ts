import settings from 'settings'

const { load, post } = settings('llms-txt')

export default {
  load: (ctx) => {
    const file = ctx.pb().send('/api/_ext/llms-txt/file', {}) // first: the settings say whether the app has its own
    return { ...load(ctx), file }
  },
  post,
} satisfies pages.Handlers
