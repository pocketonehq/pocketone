<%
const { count } = require('api')
const { path } = require('billing')
const { found, dryRun } = data
const errors = found?.errors ?? []
-%>
<%- include('problem') %>
<p>This reads every item that hasn't ended from its processor again. Where the status or quantity is different there, it saves the processor's, and what the customer has changes with it. Nothing is charged. A dry run only says what would change.</p>
<form method="post" class="bar"><button name="action" value="dry">Dry run</button> <button class="primary" name="action" value="reconcile">Reconcile now</button> <a class="button" href="/_/billing/settings">Back</a></form>
<% if (found) { -%>
<p class="done" role="status"><%= dryRun ? 'Would change' : 'Changed' %> <%= found.changed.length %> of <%= found.checked %> checked<%= errors.length ? `; ${count(errors.length, 'error')}` : '' %>.</p>
<% if (found.changed.length || errors.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Item</th><th scope="col"><%= dryRun ? 'Would change' : 'Changed' %></th></tr></thead>
<tbody>
<% for (const e of errors.slice(0, 100)) { %><tr><td><a href="<%= path('billing', 'items', e.item) %>"><%= e.item %></a></td><td class="wrong"><%= e.error %></td></tr>
<% } for (const c of found.changed.slice(0, 100)) { %><tr><td><a href="<%= path('billing', 'items', c.item) %>"><%= c.item %></a></td><td><%= c.before %> → <%= c.after %></td></tr>
<% } -%>
</tbody></table></div>
<% if (Math.max(errors.length, found.changed.length) > 100) { %><p class="muted">Only the first 100 of each are shown.</p><% } -%>
<% } } -%>
