<% const { count } = require('api'), row = require('documentrow'), ui = require('ui'), { documents, model, source } = data -%>
<div data-live>
<% if (!documents.length) { %><%- ui.empty({ title: 'No documents.', icon: 'file-text' }) %>
<% } else { -%>
<p><small><%= count(data.total, 'document') %></small></p>
<%- ui.table({
  columns: ['Name', ...(source ? [] : ['Source']), { label: 'Chunks', numeric: true }, { label: 'Size', numeric: true, nowrap: true }, 'Status'],
  rows: documents.map((d) => row({ d, model, withSource: !source })),
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
