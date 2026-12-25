<%
const L = require('ratelimits')
const { values, errors, ruleErrors, proxy } = data
const inputs = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values, errors })
const rules = values['rateLimits.rules'], rulesError = errors['rateLimits.rules']
-%>
<% const cell = (column, attrs, label, value, i, error) => { -%>
<td><input name="rule.<%= column %>" <%- attrs %> aria-label="<%= label %>" value="<%= value %>" required<% if (error) { %> aria-invalid="true" aria-describedby="rule-<%= i %>-<%= column %>"<% } %>><% if (error) { %><p class="wrong" id="rule-<%= i %>-<%= column %>"><%= error %></p><% } %></td>
<% } -%>
<% const row = (r, i, e = {}) => { -%>
<tr>
<% cell('label', 'class="label" list="labels" placeholder="users:create or /api/" autocomplete="off"', 'Applies to', r.label, i, e.label) -%>
<% cell('maxRequests', 'type="number" min="1"', 'Requests', r.maxRequests, i, e.maxRequests) -%>
<% cell('duration', 'type="number" min="1"', 'Seconds', r.duration, i, e.duration) -%>
<td><select name="rule.audience" aria-label="Who">
<% for (const [value, label] of L.audiences) { %><option value="<%= value %>"<% if (value === r.audience) { %> selected<% } %>><%= label %></option><% } %>
</select><% if (e.audience) { %><p class="wrong"><%= e.audience %></p><% } %></td>
<td><button name="remove" value="<%= i %>" formaction="#rules" formnovalidate aria-label="Remove rule <%= r.label %>">Remove</button></td>
</tr>
<% } -%>
<link rel="stylesheet" href="<%= asset('/application/requests.css') %>">
<%- include('problem') %>
<% if (data.unsaved) { %><p class="done" role="status">The rules below aren't saved yet.</p><% } -%>
<form method="post" class="settings requests" data-unsaved>
<%# Enter in an input presses the form's first button, which would be a rule's Remove -%>
<button class="unseen" tabindex="-1" aria-hidden="true">Save</button>
<input type="hidden" name="was" value="<%= data.was %>">
<% if (data.confirm) { -%>
<div class="err" role="alert">
<p>Only these addresses will be able to use the app as a superuser: <strong><%= values.superuserIPs.join(', ') %></strong>. You're at <strong><%= data.ip %></strong>. If the list doesn't cover it, you're locked out as soon as this is saved.</p>
<p>To get back in, run the app's <code>superuser ips</code> command on the server. It removes the limit.</p>
<button name="confirm" value="<%= data.confirm %>">Save and limit superusers</button>
</div>
<% } -%>

<h2 id="rules">Rate limits</h2>
<%- inputs('rateLimits.enabled') %>
<div class="scroll"><table class="rules">
<thead><tr><th scope="col">Applies to</th><th scope="col">Requests per IP</th><th scope="col">In seconds</th><th scope="col">Who</th><th scope="col"><span class="unseen">Remove</span></th></tr></thead>
<tbody><% rules.forEach((r, i) => row(r, i, ruleErrors[i])) %></tbody>
</table></div>
<% if (rulesError) { %><p class="wrong" role="alert"><%= rulesError %></p><% } -%>
<div class="bar"><button name="action" value="add" formaction="#rules" formnovalidate>Add rule</button></div>
<details><summary>What a rule can apply to</summary>
<p>For each request PocketBase looks for a rule in this order and uses the first one. Saving puts the rules in the same order.</p>
<ol>
<li>One collection's action: <code>users:create</code></li>
<li>An action of every collection: <code>*:create</code></li>
<li>A method and a path: <code>POST /a/b</code></li>
<li>A method and the start of a path, ending in a slash: <code>POST /a/b/</code></li>
<li>A path with any method: <code>/a/b</code></li>
<li>The start of a path with any method, ending in a slash: <code>/a/b/</code></li>
</ol>
<p><code>/hello</code> is <code>GET /hello</code>, <code>POST /hello</code> and so on. <code>/hello/</code> is those and everything under them, such as <code>POST /hello/a/b/c</code>.</p>
<p>When several rules apply to the same thing for guests and for signed-in users, only the one for whoever sent the request counts.</p>
<p>The actions are <% L.actions.forEach((a, i) => { %><%= i ? ', ' : '' %><code><%= a %></code><% }) %>. <code>file</code> is downloading files, and <code>auth</code> is every way to sign in.</p>
</details>
<%- inputs('rateLimits.excludedIPs') %>

<h2>Batch requests</h2>
<%- inputs('batch.enabled', 'batch.maxRequests', 'batch.timeout', 'batch.maxBodySize') %>

<h2>Proxy</h2>
<p>The app sees your IP address as <strong><%= data.ip %></strong>. <% if (proxy.seen) { %>Your request came with the proxy header <strong><%= proxy.seen %></strong>.<% } else { %>Your request came without a proxy header.<% } %></p>
<% if (proxy.seen && !proxy.trusted.includes(proxy.seen)) { -%>
<p class="err"><% if (proxy.trusted.length) { %>The headers below don't include <%= proxy.seen %>, the one your request came with.<% } else { %>The app seems to be behind a proxy. Add its header below, so the app sees each visitor's own address.<% } %></p>
<% } -%>
<p>Behind a proxy such as NGINX or Fly, every request comes from the proxy's address. The visitor's own is in a header the proxy adds, and rate limits and logs need it. If the address above isn't yours, name that header here.</p>
<p>Visitors can fake their address unless both of these hold:</p>
<ul>
<li>Only the proxy sets the header, and it replaces one that a visitor sends.</li>
<li>The app can be reached only through the proxy.</li>
</ul>
<%- inputs('trustedProxy.headers') %>
<div class="bar" data-needs-js hidden><% for (const h of proxy.suggested) { %><button type="button" data-fill="trustedProxy.headers" data-line="<%= h %>">Use <%= h %></button><% } %></div>
<%- inputs('trustedProxy.useLeftmostIP') %>

<h2>Superuser IP addresses</h2>
<p>With a list here, a stolen superuser token doesn't work from any other address. If your own address changes and you're locked out, the app's <code>superuser ips</code> command on the server removes the limit.</p>
<%- inputs('superuserIPs') %>
<div class="bar" data-needs-js hidden><button type="button" data-add="superuserIPs" data-line="<%= data.ip %>">Add yours, <%= data.ip %></button></div>
<div class="bar"><button class="primary">Save</button></div>
</form>
<template id="new-rule"><% row(L.newRule, '') %></template>
<datalist id="labels"><% for (const l of data.labels) { %><option value="<%= l %>"><% } %></datalist>
<script src="<%= asset('/application/requests.js') %>" defer></script>
