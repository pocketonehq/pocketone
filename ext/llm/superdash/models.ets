<%
const { kindLabel } = require('./_private/llm'), { count } = require('api'), row = require('./_private/model')
-%>
<% if (!data.providers.length) { -%>
<p><a href="/_/llm/providers">Add a provider</a> to see its models.</p>
<% } else { -%>
<p class="muted">Every model your providers offer, named as calls name it.</p>
<form class="bar" role="search">
<label>Kind <select name="kind"><% for (const k of data.kinds) { %><option value="<%= k %>"<% if (k === data.kind) { %> selected<% } %>><%= kindLabel(k) %></option><% } %></select></label>
<label>Search <input type="search" name="q" value="<%= data.search %>" placeholder="Name, feature, size"></label>
<label>Sort <select name="sort"><option value="price">Cheapest first</option><option value="name"<% if (data.sort === 'name') { %> selected<% } %>>By name</option></select></label>
<button>Show</button>
</form>
<% if (data.failed.length) { %><div class="err" role="alert"><% for (const f of data.failed) { %><div><strong><%= f.provider %></strong> didn't list its models: <%= f.error %></div><% } %></div><% } -%>
<% if (!data.total) { -%>
<p class="muted">No models.</p>
<% } else { -%>
<p class="muted"><%= count(data.total, 'model') %>. Listed prices are the provider's own. Measured ones are what this app's calls were billed. A price can vary with options such as quality and size.</p>
<div class="scroll"><table>
<thead><tr><th scope="col">Model</th><th scope="col">Price</th><th scope="col">About</th></tr></thead>
<tbody>
<% for (const m of data.rows) { %><%- row(m) %>
<% } -%>
</tbody></table></div>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } } -%>
