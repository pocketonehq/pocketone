<% const { count, date, link, size } = require('api'), { cost, documentState, recordHref } = require('buckets'), State = require('state'), { document: d } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<div data-live>
<p><%- State(documentState(d, data.model)) %></p>
<p class="muted"><%= [size(d.size), count(d.chunks, 'chunk'), `about ${count(d.tokens, 'token')}`, ...(d.costMicroUSD ? [cost(d.costMicroUSD) + ' to embed'] : []), `split as ${d.kind}`, `changed ${date(d.updated)} UTC`].join(' · ') %></p>
</div>
<% if (d.record) { %><p><a href="<%= recordHref(d.record) %>">Open the record it was made from</a></p><% } -%>
<% if (data.problem) { %><p class="err">The text can't be shown: <%= data.problem %></p>
<% } else { -%>
<% if (!data.whole) { %><p class="muted">This is the start of it. <a href="<%= link(ctx, { whole: 1 }) %>">Open all of it</a></p><% } -%>
<pre class="text"><%= '\n' + data.text %></pre>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
