<%
const { kindLabel } = require('./_private/llm'), { count } = require('api'), row = require('./_private/model'), ui = require('ui')
-%>
<% if (!data.providers.length) { -%>
<p><a href="/_/llm/providers">Add a provider</a> to see its models.</p>
<% } else { -%>
<p>Every model your providers offer, named as calls name it.</p>
<%- ui.form({ class: 'bar toolbar', role: 'search' },
  ui.select({ label: 'Kind', name: 'kind', value: data.kind, options: data.kinds.map((k) => ({ value: k, label: kindLabel(k) })) }),
  ui.input({ label: 'Search', type: 'search', name: 'q', value: data.search, placeholder: 'Name, feature, size' }),
  ui.select({ label: 'Sort', name: 'sort', value: data.sort === 'name' ? 'name' : 'price', options: [{ value: 'price', label: 'Cheapest first' }, { value: 'name', label: 'By name' }] }),
  ui.button({ label: 'Show' })) %>
<% if (data.failed.length) { %><div role="alert"><% for (const f of data.failed) { %><div><strong><%= f.provider %></strong> didn't list its models: <%= f.error %></div><% } %></div><% } -%>
<% if (!data.total) { -%>
<%- ui.empty({ title: 'No models.', icon: 'search-x' }) %>
<% } else { -%>
<p><small><%= count(data.total, 'model') %>. Listed prices are the provider's own. Measured ones are what this app's calls were billed. A price can vary with options such as quality and size.</small></p>
<%- ui.table({ columns: ['Model', 'Price', 'About'], rows: data.rows.map(row) }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } } -%>
