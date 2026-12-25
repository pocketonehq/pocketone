<% const { templateHref } = require('../../_private/mail') -%>
<%- include('template') %>
<form method="post" class="settings">
<label for="who">Preview for</label>
<input id="who" name="who" value="<%= data.who %>" placeholder="someone@example.com" autocomplete="off" aria-describedby="who-help">
<p class="muted help" id="who-help">An address or a record's id. Empty is a stand-in with no record.</p>
<label for="collection">The record's collection</label>
<select id="collection" name="collection"><% for (const c of data.collections) { %><option<% if (c === data.collection) { %> selected<% } %>><%= c %></option><% } %></select>
<div class="bar"><button class="primary">Preview</button><button formaction="<%= templateHref(data.t.id, 'message') %>" formtarget="_blank">Open the message in a new tab</button></div>
<% if (data.message) { %><%- include('message', { message: data.message, href: '' }) %><% } -%>
<h2>Send a test</h2>
<label for="to">Test address</label>
<input id="to" name="to" value="<%= data.to %>" placeholder="<%= data.mine %>" aria-describedby="to-help">
<p class="muted help" id="to-help">Empty sends it to you. Separate several with commas.</p>
<div class="bar"><button name="action" value="test">Send test</button></div>
</form>
