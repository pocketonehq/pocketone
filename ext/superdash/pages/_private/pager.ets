<%# Links to the other pages of a list: page, last. They keep the rest of the address. %>
<% const { link, num } = require('./api') -%>
<% if (last > 1) { -%>
<nav class="pager" aria-label="Pages">
<% if (page > 1) { %><a href="<%= link(ctx, { page: page > 2 ? page - 1 : '' }) %>" rel="prev">Previous</a><% } %>
<span class="muted">Page <%= num(page) %> of <%= num(last) %></span>
<% if (page < last) { %><a href="<%= link(ctx, { page: page + 1 }) %>" rel="next">Next</a><% } %>
</nav>
<% } -%>
