<%
const { kindLabel } = require('./_private/llm'), { count } = require('api'), row = require('./_private/model'), ui = require('ui')
-%>
<% if (!data.providers.length) { -%>
<%- ui.empty({ title: 'No models yet.', text: 'Add an AI provider to see the models it has, and what they cost.', icon: 'plug' }, ui.button({ label: 'Add provider', icon: 'plus', primary: true, href: '/_/llm/providers/new', 'data-panel': true })) %>
<% } else { -%>
<%- ui.lead('Every model your providers offer, with its price.') %>
<%- ui.search({ value: data.search, label: 'Search models', placeholder: 'Name, feature or size', clear: data.clear },
  ui.select({ 'aria-label': 'Kind', name: 'kind', value: data.kind, options: data.kinds.map((k) => ({ value: k, label: kindLabel(k) })) }),
  data.providers.length > 1 ? ui.select({ 'aria-label': 'Provider', name: 'provider', value: data.provider, options: [{ value: '', label: 'Every provider' }, ...data.providers.map((p) => p.name)] }) : '',
  ui.select({ 'aria-label': 'Sort', name: 'sort', value: data.sort, options: [{ value: 'price', label: 'Cheapest first' }, { value: 'name', label: 'By name' }] })) %>
<% if (data.failed.length) { %><div role="alert"><% for (const f of data.failed) { %><div><strong><%= f.provider %></strong> didn't list its models: <%= f.error %></div><% } %></div><% } -%>
<% if (!data.total) { -%>
<%- ui.empty({ title: data.search ? 'No models match.' : 'No models of this kind.', icon: 'search-x' }) %>
<% } else { -%>
<%- ui.table({ columns: ['Model', 'Price', 'About'], rows: data.rows.map((m) => row(m, data.kind)) }) %>
<div class="bar"><small><%= count(data.total, 'model') %></small><%- include('pager', { page: data.page, last: data.last }) %></div>
<%- ui.details('About the prices', ui.html("<p>Listed prices are the provider's own. Measured ones are what this app's calls were billed. A price can vary with options such as quality and size.</p>")) %>
<% } } -%>
