<p class="muted">Who can use the models, and how much.</p>
<% for (const g of data.groups) { -%>
<div class="bar"><h2><%= g.title %><% if (g.off) { %>: off<% } %></h2><a class="button" href="<%= g.add %>"<% if (!g.off) { %> aria-label="Add limit: <%= g.title %>"<% } %>><%= g.off ? 'Allow guests' : 'Add limit' %></a></div>
<% if (g.off) { %><p>Guest calls are refused until you set a limit for all guests together, unless the app's own code caps them.</p><% } -%>
<% if (g.some) { %><p>The limits for all guests together count only some kinds or models. Other guest calls are refused, unless the app's own code caps them.</p><% } -%>
<% if (g.none) { %><p class="muted"><%= g.none %></p><% } -%>
<% if (g.lines.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Limit</th><th scope="col">Used</th><th scope="col">Remove</th></tr></thead>
<tbody>
<% for (const l of g.lines) { -%>
<tr><td><a href="/_/llm/limits/edit/<%= l.id %>"><%= l.words %></a></td>
<td><% if (l.said) { %><span class="<%= l.full ? 'wrong' : 'muted' %>"><%= l.said %></span><% } if (l.share !== undefined) { %><br><progress value="<%= l.share %>" aria-hidden="true"></progress><% } %></td>
<td><a href="/_/llm/limits/remove/<%= l.id %>" aria-label="Remove <%= l.words %>">Remove</a></td></tr>
<% } -%>
</tbody></table></div>
<% } } -%>
<p class="muted">Page code says whom a call is for with <code>$llm.for(ctx)</code>. Plain <code>$llm</code> counts only toward the whole app. Limits are checked before a call and counted after it, so the last one can go over by its own cost.</p>
