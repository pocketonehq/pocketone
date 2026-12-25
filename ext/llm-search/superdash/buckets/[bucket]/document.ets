<% const { date, link, num, size } = require('api'), { cost, documentState, recordHref } = require('buckets'), State = require('state'), ui = require('ui'), { document: d } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<div data-live>
<%- ui.list([
  ['Status', State(documentState(d, data.model))],
  ['Size', size(d.size)],
  ['Chunks', num(d.chunks)],
  ['Tokens', `about ${num(d.tokens)}`],
  ['Cost to embed', d.costMicroUSD ? cost(d.costMicroUSD) : ''],
  ['Split as', d.kind],
  ['Changed', `${date(d.updated)} UTC`],
  ['Record', d.record ? ui.link('Open the record it was made from', recordHref(d.record)) : ''],
]) %>
</div>
<% if (data.problem) { %><%- ui.notice('bad', `The text can't be shown: ${data.problem}`) %>
<% } else { -%>
<% if (!data.whole) { %><p><small>This is the start of it. <a href="<%= link(ctx, { whole: 1 }) %>">Open all of it</a></small></p><% } -%>
<div class="document"><%- ui.code(data.text) %></div>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
