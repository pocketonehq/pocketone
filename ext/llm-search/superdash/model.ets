<% const { modelLabel } = require('models'), { count, num } = require('api'), { list, status: st, listed, others } = data, left = st.embedded < st.chunks -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<p class="muted">One model embeds every bucket, so any of them can be searched together. The first one is picked for you: the cheapest your providers offer. Change it and everything is embedded again in the background.</p>
<%- include('nomodels', { list, what: 'embedding', then: 'Anything not embedded yet waits until there is one.' }) %>
<% if (list.models.length && list.failed.length) { %><div class="err"><%- include('failures', { list }) %></div><% } -%>
<% if (listed) { %><p>Every bucket is embedded with <code><%= st.model %></code>.</p>
<% } else if (st.model) { %><p>Your buckets use <code><%= st.model %></code>, which none of your providers lists now. Bring its provider back, or change to another model.</p><% } -%>
<div data-live>
<% if (st.model && list.models.length) { -%>
<% if (left) { -%>
<p data-busy>Embedding: <%= num(st.embedded) %> of <%= count(st.chunks, 'chunk') %> (<%= Math.floor((100 * st.embedded) / st.chunks) %>%). Search keeps working; chunks not done yet are found by keywords.</p>
<progress value="<%= st.embedded %>" max="<%= st.chunks %>" aria-label="Embedded"></progress>
<% } else { %><p><%= st.chunks ? `All ${count(st.chunks, 'chunk')} are embedded.`.replace('All 1 chunk are', 'The 1 chunk is') : 'Nothing to embed yet.' %></p><% } -%>
<% } -%>
</div>
<% if (others.length) { -%>
<form action="/_/llm-search/change-model" method="<%= st.chunks ? 'get' : 'post' %>" class="settings">
<label for="to">Change to</label>
<select id="to" name="to" required><option value="">Select a model</option>
<% for (const m of others) { %><option value="<%= m.id %>"><%= modelLabel(m) %></option><% } %>
</select>
<button class="primary">Use this model</button>
</form>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
