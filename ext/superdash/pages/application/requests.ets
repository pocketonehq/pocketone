<%
const L = require('ratelimits'), ui = require('ui'), { count } = require('api')
const { values, errors, ruleErrors, proxy } = data
const trusted = values['trustedProxy.headers'], missing = !!proxy.seen && !proxy.trusted.includes(proxy.seen)
const wrong = (...keys) => keys.some((k) => errors[k])
const inputs = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values, errors })
const rules = values['rateLimits.rules'], rulesError = errors['rateLimits.rules']
// One rule as a row of inputs. A row's inputs have no ids of their own unless one has an error to point to.
const cell = (column, label, value, i, error, more) =>
  ui.input({ name: 'rule.' + column, id: `rule-${i}-${column}`, 'aria-label': label, value, required: true, error, ...more })
const row = (r, i, e = {}) => [
  cell('label', 'Applies to', r.label, i, e.label, { list: 'labels', placeholder: 'users:create or /api/', autocomplete: 'off' }),
  cell('maxRequests', 'Requests', r.maxRequests, i, e.maxRequests, { type: 'number', min: 1 }),
  cell('duration', 'Seconds', r.duration, i, e.duration, { type: 'number', min: 1 }),
  ui.select({ name: 'rule.audience', id: `rule-${i}-audience`, 'aria-label': 'Who', value: r.audience, error: e.audience, options: L.audiences.map(([value, label]) => ({ value, label })) }),
  ui.button({ icon: 'trash-2', small: true, name: 'remove', value: i, formaction: '#rules', formnovalidate: true, title: 'Remove rule ' + r.label }),
]
const table = (rows) => ui.table({
  columns: ['Applies to', 'Requests per IP', 'In seconds', 'Who', { label: 'Remove', end: true, unseen: true }],
  rows, body: { 'data-rules': true },
})
// A subject that's set once or never: folded, with how it's set now beside its name.
const part = (title, state, open, content) => { -%>
<details class="part"<% if (open) { %> open<% } %>><summary><span><%= title %></span><small><%- typeof state === 'string' ? ui.escape(state) : state %></small></summary>
<% content() -%>
</details>
<% }
-%>
<link rel="stylesheet" href="<%= asset('/application/requests.css') %>">
<%- include('problem') %>
<% if (data.unsaved) { %><div role="status">The rules below aren't saved yet.</div><% } -%>
<form method="post" id="requests" class="settings" data-unsaved>
<%# Enter in an input presses the form's first button, which would be a rule's Remove -%>
<button class="unseen" tabindex="-1" aria-hidden="true">Save</button>
<input type="hidden" name="was" value="<%= data.was %>">
<% if (data.confirm) { -%>
<div role="alert">
<p>Only these addresses will be able to use the app as a superuser: <strong><%= values.superuserIPs.join(', ') %></strong>. You're at <strong><%= data.ip %></strong>. If the list doesn't cover it, you're locked out as soon as this is saved.</p>
<p>To get back in, run the app's <code>superuser ips</code> command on the server. It removes the limit.</p>
<%- ui.buttons(ui.button({ label: 'Save and limit superusers', danger: true, name: 'confirm', value: data.confirm })) %>
</div>
<% } -%>

<fieldset id="rules"><legend>Rate limits</legend>
<%- inputs('rateLimits.enabled') %>
<div<% if (!rulesError && !Object.keys(ruleErrors).length) { %> data-show-if="rateLimits.enabled"<% } %>>
<%- table(rules.map((r, i) => row(r, i, ruleErrors[i]))) %>
<% if (rulesError) { %><%- ui.notice('bad', rulesError) %><% } -%>
<%- ui.buttons(ui.button({ label: 'Add rule', icon: 'plus', name: 'action', value: 'add', formaction: '#rules', formnovalidate: true })) %>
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
</div>
</fieldset>

<% part('Proxy', !trusted.length && !missing ? 'Not set' : missing ? ui.badge('Needs a header', 'warn') : trusted.join(', '), missing || wrong('trustedProxy.headers', 'trustedProxy.useLeftmostIP'), () => { -%>
<p>The app sees your IP address as <strong><%= data.ip %></strong>. <% if (proxy.seen) { %>Your request came with the proxy header <strong><%= proxy.seen %></strong>.<% } else { %>Your request came without a proxy header.<% } %></p>
<% if (missing) { -%>
<div role="note" class="warn"><% if (proxy.trusted.length) { %>The headers below don't include <%= proxy.seen %>, the one your request came with.<% } else { %>The app seems to be behind a proxy. Add its header below, so the app sees each visitor's own address.<% } %></div>
<% } -%>
<%- inputs('trustedProxy.headers') %>
<%- ui.buttons(...proxy.suggested.map((h) => ui.button({ label: 'Use ' + h, small: true, type: 'button', 'data-fill': 'trustedProxy.headers', 'data-line': h, 'data-needs-js': true, hidden: true }))) %>
<%- inputs('trustedProxy.useLeftmostIP') %>
<details><summary>When this is needed, and when it's safe</summary>
<p>Behind a proxy such as NGINX or Fly, every request comes from the proxy's address. The visitor's own is in a header the proxy adds, and rate limits and logs need it. If the address above isn't yours, name that header here.</p>
<p>Visitors can fake their address unless both of these hold:</p>
<ul>
<li>Only the proxy sets the header, and it replaces one that a visitor sends.</li>
<li>The app can be reached only through the proxy.</li>
</ul>
</details>
<% }) -%>

<% part('Superusers\' IP addresses', values.superuserIPs.length ? count(values.superuserIPs.length, 'address', 'addresses') + ' allowed' : 'Any address', !!data.confirm || wrong('superuserIPs'), () => { -%>
<p>With a list here, a stolen superuser token doesn't work from any other address. If your own address changes and you're locked out, the app's <code>superuser ips</code> command on the server removes the limit.</p>
<%- inputs('superuserIPs') %>
<%- ui.buttons(ui.button({ label: `Add yours, ${data.ip}`, icon: 'plus', small: true, type: 'button', 'data-add': 'superuserIPs', 'data-line': data.ip, 'data-needs-js': true, hidden: true })) %>
<% }) -%>

<% part('Batch requests', values['batch.enabled'] ? 'On' : 'Off', wrong('batch.enabled', 'batch.maxRequests', 'batch.timeout', 'batch.maxBodySize'), () => { -%>
<%- inputs('batch.enabled', 'batch.maxRequests', 'batch.timeout', 'batch.maxBodySize') %>
<% }) -%>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<template id="new-rule"><%- table([row(L.newRule, 'new')]) %></template>
<datalist id="labels"><% for (const l of data.labels) { %><option value="<%= l %>"><% } %></datalist>
<script src="<%= asset('/application/requests.js') %>" defer></script>
