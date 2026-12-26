<% const { count } = require('api'), row = require('documentrow'), ui = require('ui'), { b, documents, model, source } = data -%>
<% if (!source) slot('actions', () => { %><%- include('bucketactions', { b }) %><% }) -%>
<div data-live>
<% if (!documents.length) { %><%- ui.empty({ title: 'No documents.', icon: 'file-text' }) %>
<% } else { -%>
<%- ui.table({
  columns: ['Name', ...(source ? [] : ['Source']), { label: 'Chunks', numeric: true }, { label: 'Size', numeric: true, nowrap: true }, 'Status'],
  rows: documents.map((d) => row({ d, model, withSource: !source })),
}) %>
<div class="bar"><small><%= count(data.total, 'document') %></small>
<%- include('pager', { page: data.page, last: data.last }) %></div>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
