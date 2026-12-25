<% const { cost } = require('buckets'), Passage = require('passage'), ui = require('ui'), { found } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<p>See what your app gets from <code>$llm.search</code> and <code>enrich</code>: the passages that match best, by meaning (your embedding model) and by words together.</p>
<div data-load="/_/llm-search/notice"></div>
<form>
<%- ui.input({ label: 'Search for', name: 'q', type: 'search', value: data.q, placeholder: 'A question or a few words' }) %>
<%- include('pick', { buckets: data.buckets, picked: data.picked }) %>
<%- ui.buttons(
  ui.button({ label: 'Search', icon: 'search', primary: true }),
  ui.button({ label: 'Draw at random', icon: 'dices', name: 'draw', value: '1', title: "Passages picked at random. Nothing is embedded, so it's free." })) %>
</form>
<%- include('problem') %>
<% if (found) { -%>
<% if (!found.results.length) { %><%- ui.empty({ title: data.draw ? 'Nothing to draw from.' : 'No matches.', icon: 'search-x' }) %>
<% } else if (data.draw) { %><p><small>Passages picked at random, as <code>$llm.search.sample</code> gives them.</small></p>
<% } else { %><p><small>Hybrid search (semantic with <%= found.model %>, plus keywords)<% if (found.usage.costMicroUSD) { %>; the query cost <%= cost(found.usage.costMicroUSD) %><% } %>.</small></p>
<% } -%>
<% for (const r of found.results) { -%>
<%- Passage({ bucket: r.bucket, source: r.source, name: r.document, heading: r.heading, lines: [r.startLine, r.endLine], record: r.record, text: r.text, score: data.draw ? undefined : r.score }) %>
<% } -%>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
