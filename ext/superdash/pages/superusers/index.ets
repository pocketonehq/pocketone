<% const { date } = require('api'), ui = require('ui') -%>
<% slot('actions', () => { -%>
<%- ui.button({ label: 'Add superuser', icon: 'plus', primary: true, href: '/_/superusers/new' }) %>
<%- ui.button({ label: 'Sign-in options', icon: 'key-round', href: '/_/collections/_superusers/sign-in' }) %>
<% }) -%>
<p>These accounts can do everything in this app.</p>
<%- ui.table({
  columns: ['Email', { label: 'Added (UTC)', nowrap: true }],
  rows: data.superusers.map((s) => [
    [ui.link(s.email, '/_/superusers/' + s.id), s.id === ctx.auth.id ? [' ', ui.muted('(you)')] : ''],
    date(s.created),
  ]),
}) %>
