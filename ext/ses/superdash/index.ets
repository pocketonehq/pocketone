<%
const { steps, endpoint, verified } = data, ui = require('ui')
const states = { done: ['Done', 'ok'], todo: ['To do'], waiting: ['Waiting', 'info'], failed: ['Failed', 'bad'] }
-%>
<%- include('settings') %>
<section id="setup"<% if (steps.some((s) => s.state === 'waiting')) { %> data-waiting<% } %>>
<h2>Bounce reporting</h2>
<% if (verified) { -%>
<%- ui.notice('ok', `Bounces and complaints reach this app. Verified ${verified} UTC.`) %>
<% } else { -%>
<p>Bulk mail waits until a bounce has come back from SES. Work through these steps, then send a test bounce.</p>
<% } -%>
<% if (data.setupProblem) { %><%- ui.notice('bad', data.setupProblem) %><% } -%>
<ol>
<% for (const s of steps) { -%>
<li>
<p><strong><%= s.title %></strong> <%- ui.badge(...states[s.state]) %></p>
<% for (const line of s.body) { %><p><small><%= line %></small></p>
<% } -%>
<% if (s.detail) { %><% if (s.state === 'failed') { %><%- ui.notice('bad', s.detail) %><% } else { %><p><%= s.detail %></p><% } } -%>
<% if (s.id === 'subscribe' || s.manual || s.action) { -%>
<form method="post">
<input type="hidden" name="step" value="<%= s.id %>">
<% if (s.manual) { %><input type="hidden" name="done" value="<%= s.state !== 'done' %>"><% } -%>
<%- ui.buttons(
  s.id === 'subscribe' ? ui.button({ label: 'Copy the endpoint', icon: 'copy', type: 'button', 'data-copy': endpoint }) : '',
  s.manual ? ui.button({ label: s.state === 'done' ? 'Mark as not done' : 'Mark as done', 'aria-label': `${s.state === 'done' ? 'Mark as not done' : 'Mark as done'}: ${s.title}` })
    : s.action ? ui.button({ label: s.state === 'failed' || s.state === 'done' ? 'Send another test bounce' : s.action, icon: 'send' }) : '') %>
</form>
<% } -%>
</li>
<% } -%>
</ol>
</section>
<%- ui.icons('copy', 'send') %>
<script src="<%= asset('/ses/setup.js') %>" defer></script>
