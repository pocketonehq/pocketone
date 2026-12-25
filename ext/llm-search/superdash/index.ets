<% const { bucketState, href } = require('buckets'), { num, size } = require('api'), State = require('state'), ui = require('ui') -%>
<% slot('actions', () => { %><%- ui.button({ label: 'New bucket', icon: 'plus', primary: true, href: '/_/llm-search/new' }) %><% }) -%>
<p>The content your app searches and grounds its AI answers in, in buckets. Your app can make the ones it needs.</p>
<div data-load="/_/llm-search/notice"></div>
<%- ui.table({
  columns: ['Bucket', 'Made by', { label: 'Sources', numeric: true }, { label: 'Documents', numeric: true }, { label: 'Size', numeric: true, nowrap: true }, 'Status'],
  rows: data.buckets.map((b) => [
    [ui.link(b.title || b.name, href(b.name)), b.title && b.title !== b.name ? [' ', ui.mono(b.name)] : '', b.description ? [ui.html('<br>'), ui.muted(b.description)] : ''],
    b.owner, num(b.sources), num(b.documents), size(b.bytes), State(bucketState(b)),
  ]),
  empty: ui.empty({ title: 'No buckets yet.', icon: 'library' }, ui.button({ label: 'New bucket', icon: 'plus', href: '/_/llm-search/new' })),
}) %>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
