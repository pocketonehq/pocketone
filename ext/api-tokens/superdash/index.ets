<% const { date } = require('api') -%>
<p>Long-lived tokens for CI, deploys and scripts. A token acts as its owner, limited to its scopes if it has any. Send it as <code>Authorization: Bearer pbt_…</code>.</p>
<p class="bar"><a class="button primary" href="/_/api-tokens/new">New token</a></p>
<% if (!data.tokens.length) { -%>
<p class="muted">No API tokens yet.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Token</th><th scope="col">Owner</th><th scope="col">Can do</th><th scope="col">Expires (UTC)</th><th scope="col">Last used (UTC)</th><th scope="col"><span class="unseen">Revoke</span></th></tr></thead>
<tbody>
<% for (const t of data.tokens) { -%>
<tr><td><%= t.name %><% if (t.clientId) { %> <span class="muted">oauth: <%= t.clientId %></span><% } %></td>
<td><code><%= t.prefix %>…</code></td>
<td><%= t.ownerEmail || t.owner %> <span class="muted"><%= t.ownerCollection %></span></td>
<td><% if (t.can.length) { t.can.forEach((c, i) => { %><%= i ? ', ' : '' %><span title="<%= c.scope %>"><%= c.title %></span><% }) } else { %>Everything its owner can do<% } %></td>
<td><%= date(t.expires).slice(0, 16) || 'Never' %></td>
<td><% if (t.lastUsed) { %><%= date(t.lastUsed).slice(0, 16) %> <span class="muted">from <%= t.lastIp %></span><% } else { %>Never<% } %></td>
<td><a href="/_/api-tokens/<%= t.id %>/revoke" aria-label="Revoke <%= t.name || t.prefix %>">Revoke</a></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
