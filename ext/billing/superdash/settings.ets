<% const { checkout, processors } = data.procs -%>
<h2>Payment processors</h2>
<% if (!processors.length) { -%>
<p class="muted">None installed. Add a processor extension (Stripe, Paddle, Creem) to this app's build.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Processor</th><th scope="col">Status</th><th scope="col">Setup</th></tr></thead>
<tbody>
<% for (const p of processors) { -%>
<tr><td><strong><%= p.title || p.name %></strong></td>
<td><% if (p.configured) { %>Ready<% } else { %><span class="wrong">Needs keys</span><% } %><%= p.sandbox ? ', test mode' : '' %><%= p.name === checkout ? ', takes checkouts' : '' %><%= p.merchantOfRecord ? ', merchant of record' : '' %></td>
<td><% if (p.setupUrl) { %><a href="<%= p.setupUrl %>"><%= p.configured ? 'Settings' : 'Set up' %></a><% } else { %>Webhook URL: <code><%= p.webhookUrl %></code> <button type="button" data-copy="<%= p.webhookUrl %>">Copy</button><% } %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
<h2>Reconcile</h2>
<p>Read every item that hasn't ended from its processor again and fix what's different. <a href="/_/billing/settings/reconcile">Reconcile</a></p>
<h2>Settings</h2>
<% if (data.settings) { %><%- include('settings') %><% } else { %><p class="muted">Settings need the Settings extension (ext/settings).</p><% } -%>
