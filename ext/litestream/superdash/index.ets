<% const ui = require('ui'), h = data.history -%>
<h2>Restore the database</h2>
<% if (h.failed) { -%>
<div role="alert">The history can't be read: <%= h.failed %></div>
<% } else if (h.restoring) { -%>
<%- include('restoring') %>
<% } else if (!h.from) { -%>
<%- ui.empty({ title: 'No history yet.', text: 'It starts with the first change to the database.', icon: 'history' }) %>
<% } else { -%>
<p>To any second from <%= h.from %> to <%= h.to %>. The history is kept <%= h.place %>. It covers records, collections and settings, not uploaded files.</p>
<% if (h.last?.error) { -%>
<div role="alert">The last restore, on <%= h.last.done %>, failed: <%= h.last.error %></div>
<% } else if (h.last) { -%>
<div role="status">Last restore: to <%= h.last.at %>, on <%= h.last.done %>.<% if (h.last.before) { %> <a href="?at=<%= h.last.before %>">Use the time just before it</a><% } %></div>
<% } -%>
<form action="/_/litestream/restore" class="settings">
<%- ui.input({ label: 'Restore to (UTC)', name: 'at', type: 'datetime-local', step: 1, min: h.min, max: h.max, value: h.at, required: true }) %>
<%- ui.buttons(ui.button({ label: 'Restore', icon: 'history' })) %>
</form>
<% } -%>
<h2>Settings</h2>
<%- include('settings') %>
