<% const { href } = require('../../collections/_private/records'), ui = require('ui'), { kind, rows } = data -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<%- ui.toolbar(ui.html(include('switch'))) %>
<p><small><%= kind.help %></small></p>
<%- ui.table({
  columns: ['Collection', kind.label + ' rule'],
  rows: rows.map(({ c, rule }) => [
    ui.link(c.name, href(c, 'rules')),
    rule === null ? ui.badge(kind.nobody || 'Superusers only') : rule === '' ? ui.badge(kind.anyone || 'Anyone', 'warn') : ui.mono(rule),
  ]),
  empty: 'No collections have this rule.',
}) %>
