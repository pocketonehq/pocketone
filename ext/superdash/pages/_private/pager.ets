<%# Links to the other pages of a list: page, last. They keep the rest of the address; a page with its own way of
    making addresses gives link, a function of the changes to the query. label names the list for screen readers. %>
<% const { link, num } = require('./api'), ui = require('ui'), to = locals.link ?? ((change) => link(ctx, change)) -%>
<% if (last > 1) { -%>
<nav class="pager" aria-label="<%= locals.label ?? 'Pages' %>">
<% if (page > 1) { %><a href="<%= to({ page: page > 2 ? page - 1 : '' }) %>" rel="prev"><%- ui.icon('chevron-left') %>Previous</a><% } %>
<span class="muted">Page <%= num(page) %> of <%= num(last) %></span>
<% if (page < last) { %><a href="<%= to({ page: page + 1 }) %>" rel="next">Next<%- ui.icon('chevron-right') %></a><% } %>
</nav>
<% } -%>
