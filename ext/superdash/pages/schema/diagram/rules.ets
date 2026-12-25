<% const { link } = require('api'), { href } = require('../../collections/_private/records'), { kind, rows } = data -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<div class="bar"><%- include('switch') %></div>
<nav class="kinds" aria-label="Rule">
<% for (const k of data.kinds) { -%>
<a href="<%= link(ctx, { rule: k.name }) %>"<% if (k === kind) { %> aria-current="page"<% } %>><%= k.label %></a>
<% } -%>
</nav>
<p class="muted"><%= kind.help %></p>
<% if (rows.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Collection</th><th scope="col"><%= kind.label %> rule</th></tr></thead>
<tbody>
<% for (const { c, rule } of rows) { -%>
<tr><th scope="row"><a href="<%= href(c, 'rules') %>"><%= c.name %></a></th><td><% if (rule === null) { %><%= kind.nobody || 'Superusers only' %><% } else if (rule === '') { %><strong><%= kind.anyone || 'Anyone' %></strong><% } else { %><code><%= rule %></code><% } %></td></tr>
<% } -%>
</tbody></table></div>
<% } else { %><p>No collections have this rule.</p><% } -%>
