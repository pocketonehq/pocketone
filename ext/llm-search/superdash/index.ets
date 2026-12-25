<% const { bucketState, href } = require('buckets'), { num, size } = require('api'), State = require('state') -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<p class="muted">The content your app searches and grounds its AI answers in, in buckets. Your app can make the ones it needs.</p>
<div data-load="/_/llm-search/notice"></div>
<p class="bar"><a class="button primary" href="/_/llm-search/new">New bucket</a></p>
<% if (!data.buckets.length) { %><p class="muted">No buckets yet.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Bucket</th><th scope="col">Made by</th><th scope="col">Sources</th><th scope="col">Documents</th><th scope="col">Size</th><th scope="col">Status</th></tr></thead>
<tbody>
<% for (const b of data.buckets) { -%>
<tr><td><a href="<%= href(b.name) %>"><%= b.title || b.name %></a><% if (b.title && b.title !== b.name) { %> <span class="muted"><%= b.name %></span><% } %><% if (b.description) { %><div class="muted help"><%= b.description %></div><% } %></td>
<td><%= b.owner %></td><td><%= num(b.sources) %></td><td><%= num(b.documents) %></td><td class="line"><%= size(b.bytes) %></td><td><%- State(bucketState(b)) %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
