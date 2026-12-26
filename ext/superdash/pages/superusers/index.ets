<% const { date } = require('api'), ui = require('ui') -%>
<% slot('actions', () => { -%>
<%- ui.button({ label: 'Add superuser', icon: 'plus', primary: true, href: '/_/superusers/new', 'data-panel': true }) %>
<% }) -%>
<%- ui.lead('These accounts can do everything in this app. ', ui.link('Sign-in options', '/_/collections/_superusers/sign-in')) %>
<%- ui.table({
  columns: ['Email', { label: 'Added (UTC)', nowrap: true }],
  rows: data.superusers.map((s) => [
    [ui.link(s.email, '/_/superusers/' + s.id, { 'data-panel': true }), s.id === ctx.auth.id ? [' ', ui.muted('(you)')] : ''],
    date(s.created).slice(0, 16),
  ]),
}) %>
