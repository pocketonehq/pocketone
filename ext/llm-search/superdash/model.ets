<% const { modelLabel } = require('models'), { count, num } = require('api'), ui = require('ui'), { list, status: st, listed, others } = data, left = st.embedded < st.chunks -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- ui.lead('One model embeds every bucket, so they can be searched together. The first is picked for you: the cheapest your providers offer.') %>
<%- include('nomodels', { list, what: 'embedding', then: 'Anything not embedded yet waits until there is one.' }) %>
<% if (list.models.length && list.failed.length) { %><div role="alert"><%- include('failures', { list }) %></div><% } -%>
<% if (st.model) { -%>
<article>
<% if (listed) { %><p>Every bucket is embedded with <code><%= st.model %></code>.</p>
<% } else { %><p>Your buckets use <code><%= st.model %></code>, which none of your providers lists now. Bring its provider back, or change to another model.</p><% } -%>
<div data-live>
<% if (list.models.length) { -%>
<% if (left) { -%>
<p data-busy>Embedding: <%= num(st.embedded) %> of <%= count(st.chunks, 'chunk') %> (<%= Math.floor((100 * st.embedded) / st.chunks) %>%). Search keeps working; chunks not done yet are found by keywords.</p>
<progress class="search-progress" value="<%= st.embedded %>" max="<%= st.chunks %>" aria-label="Embedded"></progress>
<% } else { %><p><%= st.chunks ? `All ${count(st.chunks, 'chunk')} are embedded.`.replace('All 1 chunk are', 'The 1 chunk is') : 'Nothing to embed yet.' %></p><% } -%>
<% } -%>
</div>
</article>
<% } -%>
<% if (others.length) { -%>
<form action="/_/llm-search/model/change" method="<%= st.chunks ? 'get' : 'post' %>" class="settings">
<%- ui.select({ label: 'Change to', name: 'to', required: true, help: st.chunks ? 'Everything is then embedded again, in the background.' : '', options: [{ value: '', label: 'Select a model' }, ...others.map((m) => ({ value: m.id, label: modelLabel(m) }))] }) %>
<%- ui.buttons(ui.button({ label: 'Use this model', primary: true }), ui.button({ label: 'Cancel', href: '/_/llm-search/', 'data-back': true })) %>
</form>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
