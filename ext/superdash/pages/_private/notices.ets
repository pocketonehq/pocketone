<%# What extensions say on this page: data.notices, from settings.ts. %>
<% const ui = require('ui') -%>
<% for (const n of data.notices ?? []) { %><div role="note"><strong><%= n.title %></strong>: <%= n.text %><% if (n.copy) { %> <%- ui.copy(n.copy) %><% } if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } %></div>
<% } -%>
