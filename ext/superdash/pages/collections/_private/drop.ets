<% const { c, whole, n } = data, { records } = require('./schema'), { href } = require('./records') -%>
<%- include('problem') %>
<p><% if (c.view) { %>Delete the view <strong><%= c.name %></strong>? The records it shows stay in their own collections.<% } else { %>Delete <% if (whole) { %>the collection <strong><%= c.name %></strong> with its <%= records(n) %><% } else { %>all <%= records(n) %> of <strong><%= c.name %></strong><% } %> and their files? This can't be undone.<% if (!whole) { %> Records that point to them may be deleted too, when their relation is set to.<% } } %></p>
<form method="post" class="settings">
<label for="name">Type <strong><%= c.name %></strong> to go on</label>
<input id="name" name="name" required autocomplete="off" spellcheck="false">
<div class="bar"><button class="danger"><%= whole ? 'Delete collection' : `Delete ${records(n)}` %></button> <a class="button" href="<%= href(c, 'schema') %>">Cancel</a></div>
</form>
