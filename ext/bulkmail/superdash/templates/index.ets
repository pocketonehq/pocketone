<% const { badge, topic } = require('../_private/bits'), { templateHref } = require('../_private/mail'), { count, date, num } = require('api'), ui = require('ui'), { rows } = data
const add = (primary) => ui.form({ method: 'post' }, ui.button({ label: 'New template', icon: 'plus', primary }))
-%>
<% slot('actions', () => { %><%- add(true) %><% }) -%>
<p>Mail templates are mail your code sends to whoever it names, when it names them: a welcome when an account is verified, a notice when a talk is accepted. They have no audience or schedule. Campaigns do.</p>
<%- include('problem') %>
<% if (rows.length) { %><p><small><%= count(rows.length, 'mail template') %></small></p><% } -%>
<%- ui.table({
  columns: ['Name', 'Topic', { label: 'Sends (7 days)', numeric: true }, 'Status', { label: 'Updated', nowrap: true }],
  rows: rows.map((t) => [ui.link(t.name, templateHref(t.id)), topic(t), num(t.sends), badge(t.paused ? 'paused' : 'active'), date(t.updated)]),
  empty: ui.empty({ title: 'No mail templates yet', icon: 'mail-plus' }, add(false)),
}) %>
