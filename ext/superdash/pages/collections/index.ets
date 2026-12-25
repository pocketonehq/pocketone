<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (!data.locked) { slot('actions', () => { %><%- ui.button({ label: 'New collection', icon: 'plus', primary: true, href: '/_/collections/new-collection' }) %><% }) } -%>
<%- ui.toolbar(ui.input({ type: 'search', 'data-find': true, placeholder: 'Find a collection', 'aria-label': 'Find a collection', autocomplete: 'off', hidden: true })) %>
<% for (const { heading, rows, pins } of data.groups) { if (!rows.length && !pins) continue -%>
<section class="group-of<% if (pins) { %> pins<% } %>"<% if (pins) { %> hidden<% } %>>
<% if (heading) { %><h2><%= heading %></h2><% } %>
<%- ui.table({
  columns: ['Name', 'Type'],
  rows: rows.map((c) => ({ attrs: { 'data-id': c.id }, cells: [
    ui.link(c.name, '/_/collections/' + c.name),
    [ui.badge(c.type), data.noProviders(c) ? [' ', ui.link('OAuth2 is on without a provider', `/_/collections/${c.name}/sign-in`, { class: 'warning' })] : ''],
  ] })),
}) %>
</section>
<% } -%>
<p class="none" hidden>No collection has that in its name, type or id.</p>
<%- ui.icons('pin', 'pin-off') %>
<script src="<%= asset('/collections/collections.js') %>" defer></script>
