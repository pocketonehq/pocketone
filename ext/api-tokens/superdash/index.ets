<% const { date } = require('api'), ui = require('ui') -%>
<% slot('actions', () => { %><%- ui.button({ label: 'New token', icon: 'plus', primary: true, href: '/_/api-tokens/new' }) %><% }) -%>
<p>Long-lived tokens for CI, deploys and scripts. A token acts as its owner, limited to its scopes if it has any. Send it as <code>Authorization: Bearer pbt_…</code>.</p>
<%- ui.table({
  columns: [{ label: 'Name', nowrap: true }, { label: 'Token', nowrap: true }, 'Owner', 'Can do', { label: 'Expires (UTC)', nowrap: true }, 'Last used (UTC)', { label: 'Revoke', end: true, unseen: true }],
  rows: data.tokens.map((t) => [
    [t.name, t.clientId ? [ui.html('<br>'), ui.muted('oauth: ' + t.clientId)] : ''],
    ui.mono(t.prefix + '…'),
    [t.ownerEmail || t.owner, ui.html('<br>'), ui.muted(t.ownerCollection)],
    t.can.length ? t.can.map((c, i) => [i ? ', ' : '', ui.html(`<span title="${ui.escape(c.scope)}">${ui.escape(c.title)}</span>`)]) : 'Everything its owner can do',
    date(t.expires).slice(0, 16) || ui.muted('Never'),
    t.lastUsed ? [date(t.lastUsed).slice(0, 16), ' ', ui.muted('from ' + t.lastIp)] : ui.muted('Never'),
    ui.button({ icon: 'trash-2', small: true, href: `/_/api-tokens/${t.id}/revoke`, title: 'Revoke ' + (t.name || t.prefix) }),
  ]),
  empty: ui.empty({ title: 'No API tokens yet.', icon: 'key-round' }, ui.button({ label: 'New token', icon: 'plus', href: '/_/api-tokens/new' })),
}) %>
