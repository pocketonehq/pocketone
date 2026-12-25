<% const { href, totals } = require('buckets'), Row = require('sourcerow'), { b, rows, page, last, model } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<% if (b.description) { %><p><% if (b.owner) { %><%= b.owner %> wants: <% } %><%= b.description %></p><% } -%>
<div data-load="/_/llm-search/notice"></div>
<p class="bar"><a class="button primary" href="<%= href(b.name, 'add') %>">Add source</a>
<a class="button" href="/_/llm-search/search?bucket=<%= b.name %>">Try a search</a>
<a class="button" href="/_/llm-search/chat?bucket=<%= b.name %>">Try a chat</a></p>
<div data-live>
<% if (!rows.length) { %><p class="muted">Nothing in this bucket yet.</p>
<% } else { -%>
<p class="muted"<% if (data.busy) { %> data-busy<% } %>><%= totals(b) %></p>
<div class="scroll"><table>
<thead><tr><th scope="col">Source</th><th scope="col">Documents</th><th scope="col">Size</th><th scope="col">Status</th><th scope="col">Actions</th></tr></thead>
<tbody>
<% for (const s of rows) { %><%- Row({ s, model, page }) %>
<% } -%>
</tbody></table></div>
<%- include('pager', { page, last }) %>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
