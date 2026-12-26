<%
const ui = require('ui'), h = data.history
const kept = ui.details(h.place ? `The history is kept ${h.place}` : 'Where the history is kept', ui.html(include('settings')))
-%>
<% if (h.failed) { -%>
<div role="alert">The history can't be read: <%= h.failed %></div>
<%- include('settings') %>
<% } else if (h.restoring) { -%>
<%- include('restoring') %>
<% } else { -%>
<% if (!h.from) { -%>
<%- ui.empty({ title: 'No history yet.', text: 'It starts with the first change to the database.', icon: 'history' }) %>
<% } else { -%>
<%- ui.lead(`Set the database back to any second from ${h.from} to ${h.to}: records, collections and settings, not uploaded files.`) %>
<% if (h.last?.error) { -%>
<div role="alert">The last restore, on <%= h.last.done %>, failed: <%= h.last.error %></div>
<% } else if (h.last) { -%>
<div<%- h.last.recent ? ' role="status"' : ' class="lead"' %>>Last restore: to <%= h.last.at %>, on <%= h.last.done %>.<% if (h.last.before) { %> <a href="?at=<%= h.last.before %>">Use the time just before it</a><% } %></div>
<% } -%>
<form action="/_/litestream/restore" class="settings">
<%- ui.input({ label: 'Restore to (UTC)', name: 'at', type: 'datetime-local', step: 1, min: h.min, max: h.max, value: h.at, required: true, help: 'You are asked once more before anything changes.' }) %>
<%- ui.buttons(ui.button({ label: 'Restore', icon: 'history', primary: true })) %>
</form>
<% } -%>
<%# open when something in it needs a look %>
<%- data.problem ? ui.html(String(kept).replace('<details>', '<details open>')) : kept %>
<% } -%>
