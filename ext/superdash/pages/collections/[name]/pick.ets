<% const { to, rows, more } = data, { href } = require('../_private/records'), ui = require('ui') -%>
<%- include('options', { ...data, chosen: [] }) %>
<p class="help"><% if (!rows.length) { %>Nothing found. <% } else if (more > 0) { %>And <%= more %> more: type to find the one you want. <% } %><% if (!to.view) { %><a href="<%= href(to, 'new') %>" target="_blank">Add one to <%= to.name %></a><% } %></p>
