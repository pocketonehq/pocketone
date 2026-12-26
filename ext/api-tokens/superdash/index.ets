<%
const { date } = require('api'), ui = require('ui'), { tokens } = data
const add = { label: 'New token', icon: 'plus', primary: true, href: '/_/api-tokens/new', 'data-panel': true }
const some = (can) => (can.length > 3 ? can.slice(0, 2) : can).map((c) => c.title).join(', ') + (can.length > 3 ? ` and ${can.length - 2} more` : '')
if (tokens.length) slot('actions', () => { %><%- ui.button(add) %><% }) -%>
<%- ui.lead('Keys for scripts, CI and deploys. A token acts as the account it belongs to, in full or only for what you choose.') %>
<%- ui.table({
  columns: ['Name', 'Owner', 'Can do', { label: 'Last used (UTC)', nowrap: true }, { label: 'Expires (UTC)', nowrap: true }, { label: 'More to do', end: true, unseen: true }],
  rows: tokens.map((t) => [
    [ui.link(t.name || t.prefix + '…', '/_/api-tokens/' + t.id, { 'data-panel': true }), ui.html('<br>'), ui.muted(t.prefix + '…', t.clientId ? ' · oauth: ' + t.clientId : '')],
    [t.ownerEmail || t.owner, ui.html('<br>'), ui.muted(t.ownerCollection)],
    t.can.length ? some(t.can) : 'Everything its owner can do',
    t.lastUsed ? date(t.lastUsed).slice(0, 16) : ui.muted('Never'),
    t.expires ? date(t.expires).slice(0, 16) : ui.muted('Never'),
    ui.menu({ title: 'More' }, ui.button({ label: 'Revoke', icon: 'trash-2', danger: true, href: `/_/api-tokens/${t.id}/revoke`, 'data-panel': 'small', 'aria-label': 'Revoke ' + (t.name || t.prefix) })),
  ]),
  empty: ui.empty({ title: 'No API tokens yet.', icon: 'key-round' }, ui.button(add)),
}) %>
