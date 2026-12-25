<% const { c, name, saved } = data, { href } = require('../../../_private/records') -%>
<%- include('problem') %>
<p>Delete the index <strong><%= name %></strong>? The records stay. Searches and sorts that use it can get slower.<% if (data.unique) { %> It's a unique index, so without it two records can have the same value.<% } %></p>
<pre><%= saved %></pre>
<form method="post" class="bar"><input type="hidden" name="was" value="<%= saved %>">
<button class="danger">Delete index</button> <a class="button" href="<%= href(c, 'indexes', name) %>">Cancel</a></form>
