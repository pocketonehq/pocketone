export default {
  load: (ctx) => ({ relay: ctx.pb().send('/api/_c/settings/v1/get', { query: { extension: 'mailrelay' } }).values }),
} satisfies pages.Handlers
