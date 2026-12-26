<% const { count, date, link, num, size } = require('api'), { cost, documentState, recordHref } = require('buckets'), State = require('state'), ui = require('ui'), { document: d } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<div class="bar" data-live><%- State(documentState(d, data.model)) %><small><%= size(d.size) %>, changed <%= date(d.updated) %> UTC</small><% if (d.record) { %><small><%- ui.link('Open the record it was made from', recordHref(d.record)) %></small><% } %></div>
<% if (data.problem) { %><%- ui.notice('bad', `The text can't be shown: ${data.problem}`) %>
<% } else { -%>
<% if (!data.whole) { %><p><small>This is the start of it. <a href="<%= link(ctx, { whole: 1 }) %>" target="_blank">Open all of it</a></small></p><% } -%>
<div class="search-document"><%- ui.code(data.text) %></div>
<% } -%>
<%- ui.details('How it was split', ui.list([
  ['Chunks', num(d.chunks)],
  ['Split as', d.kind],
  ['Tokens', `about ${num(d.tokens)}`],
  ['Cost to embed', d.costMicroUSD ? cost(d.costMicroUSD) : ''],
])) %>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
