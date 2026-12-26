<% const { bucketState, href, tryHref, waiting } = require('buckets'), { num, size } = require('api'), State = require('state'), ui = require('ui'), { buckets, model } = data -%>
<% if (!buckets.length) { -%>
<%- ui.empty({ title: 'No buckets yet.', text: 'A bucket holds content your app can search, and that its AI answers can draw on. Your app can also make the ones it needs.', icon: 'library' }, ui.button({ label: 'New bucket', icon: 'plus', primary: true, href: '/_/llm-search/new', 'data-panel': true })) %>
<% } else { -%>
<% slot('actions', () => { %><% if (buckets.some((b) => b.documents)) { %><%- ui.button({ label: 'Try it', icon: 'search', href: tryHref('search') }) %><% } %>
<%- ui.button({ label: 'New bucket', icon: 'plus', primary: true, href: '/_/llm-search/new', 'data-panel': true }) %><% }) -%>
<%- ui.lead('The content your app searches, and that its AI answers draw on, in buckets.') %>
<% if (buckets.some(waiting)) { %><div data-load="/_/llm-search/notice"></div><% } -%>
<%- ui.table({
  columns: ['Bucket', { label: 'Documents', numeric: true }, 'Status'],
  rows: buckets.map((b) => [
    [ui.link(b.title || b.name, href(b.name)), b.title && b.title !== b.name ? [' ', ui.mono(b.name)] : '',
      b.description || b.owner ? [ui.html('<br>'), ui.muted([b.description, b.owner && 'Made by ' + b.owner].filter(Boolean).join(' · '))] : ''],
    [num(b.documents), b.bytes ? [ui.html('<br>'), ui.muted(size(b.bytes))] : ''], State(bucketState(b)),
  ]),
}) %>
<p class="help"><% if (model) { %>Embedded with <code><%= model %></code>. <% } %><%- ui.link(model ? 'Change the model' : 'Choose the embedding model', '/_/llm-search/model', { 'data-panel': true }) %></p>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
<% } -%>
