<%
const { href } = require('../../collections/_private/records'), ui = require('ui'), { records, accounts } = data
const cell = ({ kind, rule, off }) => off ? 'Off' : !kind ? '–' : rule === null ? ui.badge(kind.nobody || 'Superusers only') : rule === '' ? kind.anyone ? ui.badge(kind.anyone) : ui.badge('Anyone', 'warn') : ui.mono(rule)
const table = ({ kinds, rows }) => ui.table({
  class: 'rules',
  columns: ['Collection', ...kinds.map((k) => k.label)],
  rows: rows.map(({ c, cells }) => [ui.link(c.name, href(c, 'rules')), ...cells.map(cell)]),
  empty: 'There are no collections yet.',
})
-%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<% slot('actions', () => { %><%- include('switch') %><% }) -%>
<p>What everyone but superusers can do through the API. To change a collection's rules, click its name.</p>
<%- table(records) %>
<% if (accounts.rows.length) { -%>
<h2>Accounts</h2>
<%- table(accounts) %>
<% } -%>
<details><summary>What each rule decides</summary>
<dl><% for (const k of [...records.kinds, ...accounts.kinds]) { %><dt><%= k.label %></dt><dd><%= k.help %></dd><% } %></dl>
</details>
