<% const h = data.history -%>
<h2>Restore the database</h2>
<% if (h.failed) { -%>
<div class="err" role="alert">The history can't be read: <%= h.failed %></div>
<% } else if (h.restoring) { -%>
<%- include('restoring') %>
<% } else if (!h.from) { -%>
<p class="muted">No history yet. It starts with the first change to the database.</p>
<% } else { -%>
<p>To any second from <%= h.from %> to <%= h.to %>. The history is kept <%= h.place %>. It covers records, collections and settings, not uploaded files.</p>
<% if (h.last?.error) { -%>
<div class="err">The last restore, on <%= h.last.done %>, failed: <%= h.last.error %></div>
<% } else if (h.last) { -%>
<p class="done">Last restore: to <%= h.last.at %>, on <%= h.last.done %>.<% if (h.last.before) { %> <a href="?at=<%= h.last.before %>">Use the time just before it</a><% } %></p>
<% } -%>
<form action="/_/litestream/restore" class="settings">
<label for="at">Restore to (UTC)</label>
<input type="datetime-local" id="at" name="at" step="1" min="<%= h.min %>" max="<%= h.max %>" value="<%= h.at %>" required>
<div class="bar"><button>Restore</button></div>
</form>
<% } -%>
<h2>Settings</h2>
<%- include('settings') %>
