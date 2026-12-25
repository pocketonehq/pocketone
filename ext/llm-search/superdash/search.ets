<% const { cost } = require('buckets'), Passage = require('passage'), { found } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<p class="muted">See what your app gets from <code>$llm.search</code> and <code>enrich</code>: the passages that match best, by meaning (your embedding model) and by words together.</p>
<div data-load="/_/llm-search/notice"></div>
<form>
<%- include('pick', { buckets: data.buckets, picked: data.picked }) %>
<div class="bar asking"><input name="q" type="search" value="<%= data.q %>" placeholder="A question or a few words" aria-label="Search for">
<button class="primary">Search</button>
<button name="draw" value="1" title="Passages picked at random. Nothing is embedded, so it's free.">Draw at random</button></div>
</form>
<%- include('problem') %>
<% if (found) { -%>
<% if (!found.results.length) { %><p class="muted"><%= data.draw ? 'Nothing to draw from.' : 'No matches.' %></p>
<% } else if (data.draw) { %><p class="muted">Passages picked at random, as <code>$llm.search.sample</code> gives them.</p>
<% } else { %><p class="muted">Hybrid search (semantic with <%= found.model %>, plus keywords)<% if (found.usage.costMicroUSD) { %>; the query cost <%= cost(found.usage.costMicroUSD) %><% } %>.</p>
<% } -%>
<% for (const r of found.results) { -%>
<%- Passage({ bucket: r.bucket, source: r.source, name: r.document, heading: r.heading, lines: [r.startLine, r.endLine], record: r.record, text: r.text, score: data.draw ? undefined : r.score }) %>
<% } -%>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
