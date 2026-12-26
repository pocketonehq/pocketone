<%
// The icons there are, searched by name on the server: a page has only the ones it shows.
const ui = require('ui'), { link, num } = require('api'), d = ctx.req.event.get('superdash')
const q = (ctx.req.query('q') ?? '').trim().toLowerCase(), per = 120, page = Math.max(1, parseInt(ctx.req.query('page')) || 1)
const { names, total } = d.findIcons(q, page * per)
const shown = names.slice((page - 1) * per)
meta('title', 'Icons')
data.parents = [{ label: 'Components', href: '/_/kit/' }]
-%>
<link rel="stylesheet" href="<%= asset('/kit/kit.css') %>">
<p>Every icon of <a href="https://lucide.dev/icons/" target="_blank" rel="noopener noreferrer">Lucide</a> <%= d.lucide %>. Use one by its name: <code>ui.icon('database')</code> in a page, <code>icon: 'database'</code> in <code>+superdash.ts</code>.</p>
<%- ui.toolbar(ui.search({ value: q, label: 'Search icons', placeholder: 'Search by name, such as arrow or user', clear: '/_/kit/icons' })) %>
<% if (!total) { -%>
<%- ui.empty({ title: 'No icon has that in its name.', icon: 'search-x' }) %>
<% } else { -%>
<p><small><%= num(total) %> <%= total === 1 ? 'icon' : 'icons' %></small></p>
<ul class="icons">
<% for (const name of shown) { %><li><%- ui.icon(name) %><code><%= name %></code></li>
<% } -%>
</ul>
<%- include('pager', { page, last: Math.ceil(total / per), label: 'Pages of icons' }) %>
<% } -%>
