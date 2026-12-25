<% const { c, name, saved } = data, { href } = require('../../../_private/records'), ui = require('ui') -%>
<%- include('problem') %>
<p>Delete the index <strong><%= name %></strong>? The records stay. Searches and sorts that use it can get slower.<% if (data.unique) { %> It's a unique index, so without it two records can have the same value.<% } %></p>
<pre><%= saved %></pre>
<%- ui.confirm({ label: 'Delete index', danger: true, cancel: href(c, 'indexes', name), fields: { was: saved } }) %>
