<% const { typeOf } = require('./_private/llm'), { providers } = data.saved -%>
<p class="muted">The companies whose AI models your pages can call with <code>$llm</code>, on your own keys.</p>
<p class="bar"><a class="button primary" href="/_/llm/providers/new">Add provider</a></p>
<% if (!providers.length) { -%>
<p>No providers yet. Add one to call its models.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Provider</th><th scope="col">Models are named</th><th scope="col">Key</th><th scope="col">Test</th><th scope="col">Remove</th></tr></thead>
<tbody>
<% for (const p of providers) { -%>
<tr><td><a href="/_/llm/providers/edit/<%= p.name %>"><%= p.name %></a><br><span class="muted"><%= typeOf(data.saved, p.type)?.title ?? p.type %></span></td>
<td><code><%= p.name %>/…</code></td>
<td><%= p.keySet ? p.keyHint : 'No key' %></td>
<td><form method="post" action="/_/llm/providers/test/<%= p.name %>"><button data-stay aria-label="Test <%= p.name %>">Test</button><%- include('result') %></form></td>
<td><a href="/_/llm/providers/remove/<%= p.name %>" aria-label="Remove <%= p.name %>">Remove</a></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
