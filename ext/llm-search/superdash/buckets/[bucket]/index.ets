<% const { href } = require('buckets'), { num, size } = require('api'), row = require('sourcerow'), ui = require('ui'), { b, rows, page, last, model } = data -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Add source', icon: 'plus', primary: true, href: href(b.name, 'add') }) %>
<%- ui.button({ label: 'Try a search', icon: 'search', href: '/_/llm-search/search?bucket=' + encodeURIComponent(b.name) }) %>
<%- ui.button({ label: 'Try a chat', icon: 'message-circle', href: '/_/llm-search/chat?bucket=' + encodeURIComponent(b.name) }) %><% }) -%>
<% if (b.description) { %><p><% if (b.owner) { %><%= b.owner %> wants: <% } %><%= b.description %></p><% } -%>
<div data-load="/_/llm-search/notice"></div>
<form id="refresh" method="post" action="<%= href(b.name, 'refresh') %>"><input type="hidden" name="page" value="<%= page %>"></form>
<%- ui.icons('refresh-cw', 'upload', 'trash-2') %>
<div data-live>
<% if (!rows.length) { %><%- ui.empty({ title: 'Nothing in this bucket yet.', icon: 'folder-open' }, ui.button({ label: 'Add source', icon: 'plus', href: href(b.name, 'add') })) %>
<% } else { -%>
<div<% if (data.busy) { %> data-busy<% } %>><%- ui.stats(ui.stat('Sources', num(b.sources)), ui.stat('Documents', num(b.documents)), ui.stat('Chunks', num(b.chunks)), ui.stat('Size', size(b.bytes))) %></div>
<%- ui.table({
  columns: ['Source', { label: 'Documents', numeric: true }, { label: 'Size', numeric: true, nowrap: true }, 'Status', { label: 'Actions', end: true, unseen: true }],
  rows: rows.map((s) => row({ s, model })),
}) %>
<%- include('pager', { page, last }) %>
<% } -%>
</div>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
