<%# What extensions say on this page: data.notices, from settings.ts. %>
<% for (const n of data.notices ?? []) { %><p class="muted"><strong><%= n.title %></strong>: <%= n.text %><% if (n.copy) { %> <code><%= n.copy %></code> <button type="button" data-copy="<%= n.copy %>">Copy</button><% } if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } %></p>
<% } -%>
