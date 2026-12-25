<%
const { date } = require('api')
const { bad, customerHref, grants, path, words } = require('billing')
const { offered, processor } = require('customer')
const { c } = data
-%>
<% if (c.account) { -%>
<p class="bar">
<a class="button primary" href="<%= customerHref(c.collection, c.id, 'grant') %>">Grant a SKU</a>
<a class="button" href="<%= path('collections', c.collection, 'records', c.id) %>">Open record</a>
</p>
<% } else { -%>
<p class="err">This account was deleted. Its items are still here.</p>
<% } -%>
<h2>Entitlements</h2>
<p><%= grants(c.totals) || 'Nothing active.' %></p>
<h2>Items</h2>
<% if (!c.items.length) { %><p class="muted">No items.</p><% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">SKU</th><th scope="col">Kind</th><th scope="col">Status</th><th scope="col">Quantity</th><th scope="col">Processor</th><th scope="col">Renews / ends</th><th scope="col">Note</th><th scope="col">Actions</th></tr></thead>
<tbody>
<% for (const it of c.items) { -%>
<tr>
<td><%= it.sku %><% if (!it.active) { %> <span class="muted">(inactive)</span><% } %></td>
<td><%= it.kind %></td>
<td><span<% if (bad(it.status)) { %> class="wrong"<% } %>><%= words(it.status) %></span></td>
<td><%= it.quantity %></td>
<td><% if (it.processor) { %><%= processor(ctx, it) %><br><span class="muted"><%= it.externalId %></span><% } else { %><span class="muted">manual</span><% } %></td>
<td><%= date(it.endsAt || it.renewsAt) %></td>
<td><%= it.note %></td>
<td><% offered(c, it).forEach((a, i) => { %><%= i ? ' · ' : '' %><a href="<%= a.href %>"><%= a.label %></a><% }) %></td>
</tr>
<% } -%>
</tbody></table></div>
<% } -%>
