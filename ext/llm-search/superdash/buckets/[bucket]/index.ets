<% const { href, waiting } = require('buckets'), { count, size } = require('api'), row = require('sourcerow'), ui = require('ui'), { b, rows, page, last, model } = data -%>
<% slot('actions', () => { %><%- include('bucketactions', { b }) %><% }) -%>
<% if (b.description) { %><%- ui.lead(b.owner ? b.owner + ' wants: ' : '', b.description) %><% } -%>
<% if (waiting(b)) { %><div data-load="/_/llm-search/notice"></div><% } -%>
<form id="refresh" method="post" action="<%= href(b.name, 'refresh') %>"><input type="hidden" name="page" value="<%= page %>"></form>
<%- ui.icons('refresh-cw', 'upload', 'trash-2', 'ellipsis') %>
<div data-live>
<% if (!rows.length) { %><%- ui.empty({ title: 'Nothing in this bucket yet.', text: 'Add files, web pages, a Git repository or a collection, and your app can search them.', icon: 'folder-open' }, ui.button({ label: 'Add source', icon: 'plus', primary: true, href: href(b.name, 'add'), 'data-panel': true })) %>
<% } else { -%>
<%- ui.table({
  columns: ['Source', { label: 'Documents', numeric: true }, 'Status', { label: 'More', end: true, unseen: true }],
  rows: rows.map((s) => row({ s, model })),
}) %>
<div class="bar"<% if (data.busy) { %> data-busy<% } %>><small><%= [count(b.sources, 'source'), count(b.documents, 'document'), count(b.chunks, 'chunk'), size(b.bytes)].join(', ') %></small>
<%- include('pager', { page, last }) %></div>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
