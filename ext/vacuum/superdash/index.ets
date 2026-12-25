<% const { size } = require('api'), ui = require('ui'), { own, status } = data, last = status.last -%>
<% if (own) { -%>
<%- ui.table({
  columns: ['Database', { label: 'Size', numeric: true }, { label: 'Free space in it', numeric: true }],
  rows: own.databases.map((d) => [ui.mono(d.file), size(d.size), size(d.free)]),
}) %>
<% } -%>
<% if (last?.error) { %><div role="alert">The last run, <%= last.at %>, failed: <%= last.error %></div><% } -%>
<p><% if (status.next) { %>Next run: <%= status.next %>. <% } %><% if (!last) { %>Not run yet.<% } else if (!last.error) { %>Last run: <%= last.at %>, <%= size(last.saved) %> given back to the disk.<% if (last.skipped?.length) { %> Skipped (not enough free space to be worth it): <%= last.skipped.join(', ') %>.<% } } %></p>
<%- include('settings') %>
<% if (own) { -%>
<h2>Compact now</h2>
<p>Writes wait while it runs, and it needs free disk space about the size of the database.</p>
<form method="post"><%- ui.buttons(ui.button({ label: own.running ? 'Compacting…' : 'Compact now', icon: 'shrink', name: 'action', value: 'compact', disabled: !!own.running })) %></form>
<% } -%>
