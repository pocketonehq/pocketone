<% const { count } = require('api'), Row = require('documentrow'), { documents, model, source } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<div data-live>
<% if (!documents.length) { %><p class="muted">No documents.</p>
<% } else { -%>
<p class="muted"><%= count(data.total, 'document') %></p>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><% if (!source) { %><th scope="col">Source</th><% } %><th scope="col">Chunks</th><th scope="col">Size</th><th scope="col">Status</th></tr></thead>
<tbody>
<% for (const d of documents) { %><%- Row({ d, model, withSource: !source }) %>
<% } -%>
</tbody></table></div>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
