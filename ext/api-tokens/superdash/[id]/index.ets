<% const { date } = require('api'), ui = require('ui'), { t, can } = data -%>
<% slot('actions', () => { %><%- ui.menu({ title: 'More' }, ui.button({ label: 'Revoke', icon: 'trash-2', danger: true, href: `/_/api-tokens/${t.id}/revoke` })) %><% }) -%>
<%- ui.list([
  ['Starts with', ui.mono(t.prefix + '…')],
  ['Acts as', [t.ownerEmail || t.owner, ' ', ui.muted(t.ownerCollection)]],
  ['Made by the app', t.clientId && ui.mono(t.clientId)],
  ['Last used (UTC)', t.lastUsed ? [date(t.lastUsed), t.lastIp ? ' from ' + t.lastIp : ''] : 'Never'],
  ['Expires (UTC)', date(t.expires) || 'Never'],
]) %>
<h2>What it can do</h2>
<% if (can.length) { -%>
<%- ui.list(can.map((c) => [[c.title, ui.html('<br>'), ui.mono(c.scope)], c.about || '-'])) %>
<% } else { -%>
<p>Everything its owner can do.</p>
<% } -%>
<%- ui.details('How to send it', ui.html('<p>With each request, in this header. The whole token was shown once, when it was made.</p>'), ui.code('Authorization: Bearer ' + t.prefix + '…', { copy: false })) %>
