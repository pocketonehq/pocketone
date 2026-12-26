<%
const ui = require('ui'), { own, system, q } = data
const icons = { base: 'table-2', auth: 'users', view: 'eye' }
const add = (o) => ui.button({ label: 'New collection', icon: 'plus', href: '/_/collections/new-collection', 'data-panel': true, ...o })
const table = (rows, attrs) => ui.table({
  ...attrs,
  columns: ['Name', 'Type'],
  rows: rows.map((c) => ({ attrs: { 'data-id': c.id, hidden: !data.found(c) }, cells: [
    ui.link([ui.icon(icons[c.type]), c.name], '/_/collections/' + c.name),
    [ui.muted(c.type), data.noProviders(c) ? [' ', ui.link(ui.badge('OAuth2 is on without a provider', 'warn'), `/_/collections/${c.name}/sign-in`)] : ''],
  ] })),
})
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (!data.locked && own.length) slot('actions', () => { %><%- add({ primary: true }) %><% }) -%>
<div class="collections">
<%- ui.search({ value: q, label: 'Find a collection', clear: '/_/collections/', autocomplete: 'off', 'data-find': true }) %>
<% if (own.length) { %><%- table(own, { 'data-own': true }) %>
<% } else { %><%- ui.empty({ title: 'No collections yet', text: "A collection is where the app keeps records of one kind, such as its posts.", icon: 'table-2' }, data.locked ? '' : add({ primary: true })) %><% } -%>
<p class="none"<% if (data.any) { %> hidden<% } %>>No collection has that in its name, type or id.</p>
<details class="system"<% if (q) { %> open<% } %>><summary>System collections (<%= system.length %>)</summary>
<%- table(system, { 'data-system': true }) %>
</details>
</div>
<%- ui.icons('pin', 'pin-off') %>
<script src="<%= asset('/collections/collections.js') %>" defer></script>
