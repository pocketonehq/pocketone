<% const { cost, tryHref } = require('buckets'), Passage = require('passage'), ui = require('ui'), { buckets, found, picked } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- ui.lead('The passages your app finds for a question or a few words.') %>
<% if (data.waiting) { %><div data-load="/_/llm-search/notice"></div><% } -%>
<%- ui.search({ value: data.q, label: 'Search your buckets', placeholder: 'A question or a few words', clear: tryHref('search', picked), autofocus: !found },
  buckets.length > 1 ? ui.filters({ label: 'Buckets', on: picked.length }, ui.html(include('pick', { buckets, picked }))) : '',
  ui.button({ label: 'Random passages', icon: 'dices', name: 'draw', value: '1', title: "Nothing is embedded, so it's free." })) %>
<%- include('problem') %>
<% if (found) { -%>
<% if (!found.results.length) { %><%- ui.empty({ title: data.draw ? 'Nothing to draw from.' : 'No matches.', icon: 'search-x' }) %>
<% } else if (data.draw) { %><p><small>Passages picked at random, as <code>$llm.search.sample</code> gives them.</small></p>
<% } else { %><p><small>Best matches first, by meaning (<%= found.model %>) and by words<% if (found.usage.costMicroUSD) { %>. The search cost <%= cost(found.usage.costMicroUSD) %><% } %>.</small></p>
<% } -%>
<% for (const r of found.results) { -%>
<%- Passage({ bucket: r.bucket, source: r.source, name: r.document, heading: r.heading, lines: [r.startLine, r.endLine], record: r.record, text: r.text, score: data.draw ? undefined : r.score }) %>
<% } -%>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
