<% const ui = require('ui') -%>
<p>How to call each collection's API from your app, with code for its own fields.</p>
<% for (const { heading, rows } of data.groups) { if (!rows.length) continue -%>
<% if (heading) { %><h2><%= heading %></h2><% } %>
<%- ui.table({ columns: ['Name', 'Type'], rows: rows.map((c) => [ui.link(c.name, data.href(c)), ui.badge(c.type)]) }) %>
<% } -%>
