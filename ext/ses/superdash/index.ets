<%
const { steps, endpoint, verified, errors } = data, { info, values, was } = data.settings, ui = require('ui')
const done = steps.filter((s) => s.state === 'done').length, next = steps.find((s) => s.state !== 'done')
const icons = { done: 'circle-check', todo: 'circle', waiting: 'loader', failed: 'circle-x' }, says = { waiting: ['Waiting', 'info'], failed: ['Failed', 'bad'] }
-%>
<link rel="stylesheet" href="<%= asset('/ses/ses.css') %>">
<p class="lead">Amazon SES tells this app which addresses bounce and who reports spam, and they get no more bulk mail.</p>
<%- include('problem') %>
<section id="setup"<% if (steps.some((s) => s.state === 'waiting')) { %> data-waiting<% } %>>
<% if (verified) { -%>
<%- ui.notice('ok', `Bounces and complaints reach this app. Verified ${verified} UTC.`) %>
<% } else { -%>
<p class="setup-count"><%= done %> of <%= steps.length %> steps done. Bulk mail waits until a test bounce has come back.</p>
<% } -%>
<% if (data.setupProblem) { %><%- ui.notice('bad', data.setupProblem) %><% } -%>
<ol class="steps">
<% for (const s of steps) { -%>
<li><details class="<%= s.state %>"<% if (!verified && (s === next || s.state === 'failed' || s.state === 'waiting')) { %> open<% } %>>
<summary><%- ui.icon(icons[s.state], s.state === 'done' ? 'Done:' : 'To do:') %><%= s.title %><% if (says[s.state]) { %> <%- ui.badge(...says[s.state]) %><% } %></summary>
<div>
<% for (const line of s.body) { %><p><%= line %></p>
<% } -%>
<% if (s.id === 'subscribe') { -%>
<%- ui.copy(endpoint) %>
<% for (const n of data.notices ?? []) { %><p class="help"><%= n.text %><% if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } %></p>
<% } } -%>
<% if (s.detail) { %><% if (s.state === 'failed') { %><%- ui.notice('bad', s.detail) %><% } else { %><p class="muted"><%= s.detail %></p><% } } -%>
<% if (s.manual || s.action) { -%>
<form method="post">
<input type="hidden" name="step" value="<%= s.id %>">
<% if (s.manual) { %><input type="hidden" name="done" value="<%= s.state !== 'done' %>"><% } -%>
<%- ui.buttons(
  s.manual ? ui.button({ label: s.state === 'done' ? 'Mark as not done' : 'Mark as done', primary: s === next, 'aria-label': `${s.state === 'done' ? 'Mark as not done' : 'Mark as done'}: ${s.title}` })
    : ui.button({ label: s.state === 'failed' || s.state === 'done' ? 'Send another test bounce' : s.action, icon: 'send', primary: s === next })) %>
</form>
<% } -%>
</div></details></li>
<% } -%>
</ol>
</section>
<%- ui.icons('copy', 'send', 'circle', 'circle-check', 'circle-x', 'loader') %>
<details<% if (Object.keys(errors).length || data.problem) { %> open<% } %>><summary>Accept only some SNS topics</summary>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<%- include('inputs', { fields: info.fields.filter((f) => f.type !== 'readonly'), values, errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
</details>
<script src="<%= asset('/ses/setup.js') %>" defer></script>
