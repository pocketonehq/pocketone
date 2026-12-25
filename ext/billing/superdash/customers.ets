<% const { count } = require('api'); const { customerHref } = require('billing'); const { q, status } = data -%>
<div class="bar"><form role="search">
<input type="search" name="q" value="<%= q %>" placeholder="Email, account id, subscription or customer id" aria-label="Search customers">
<select name="status" aria-label="Status"><option value="">Any status</option><% for (const [value, label] of data.options) { %><option value="<%= value %>"<% if (value === status) { %> selected<% } %>><%= label %></option><% } %></select>
<button>Search</button></form>
<% if (q || status) { %><a href="/_/billing/customers">Clear</a><% } %>
</div>
<% if (data.accounts.length) { -%>
<h2>Accounts</h2>
<ul>
<% for (const a of data.accounts) { %><li><a href="<%= customerHref(a.collectionId, a.id) %>"><%= a.email || a.id %></a></li>
<% } -%>
</ul>
<h2>Purchases and grants</h2>
<% } -%>
<% if (data.total) { %><p class="muted"><%= count(data.total, 'item') %></p><% } -%>
<%- include('items', { rows: data.rows, none: q || status ? 'No items match.' : 'Nobody has bought anything yet.' }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
