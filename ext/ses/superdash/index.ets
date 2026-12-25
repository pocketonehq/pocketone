<%
const { steps, endpoint, verified } = data
const states = { done: 'Done', todo: 'To do', waiting: 'Waiting', failed: 'Failed' }
-%>
<%- include('settings') %>
<section id="setup"<% if (steps.some((s) => s.state === 'waiting')) { %> data-waiting<% } %>>
<h2>Bounce reporting</h2>
<% if (verified) { -%>
<p>Bounces and complaints reach this app. Verified <%= verified %> UTC.</p>
<% } else { -%>
<p>Bulk mail waits until a bounce has come back from SES. Work through these steps, then send a test bounce.</p>
<% } -%>
<% if (data.setupProblem) { %><div class="err" role="alert"><%= data.setupProblem %></div><% } -%>
<ol>
<% for (const s of steps) { -%>
<li>
<p><strong><%= s.title %></strong>: <span<% if (s.state === 'failed') { %> class="wrong"<% } %>><%= states[s.state] %></span></p>
<% for (const line of s.body) { %><p class="muted"><%= line %></p>
<% } -%>
<% if (s.id === 'subscribe') { %><p><button type="button" data-copy="<%= endpoint %>">Copy the endpoint</button></p><% } -%>
<% if (s.detail) { %><p<% if (s.state === 'failed') { %> class="wrong"<% } %>><%= s.detail %></p><% } -%>
<% if (s.manual || s.action) { -%>
<form method="post" class="bar">
<input type="hidden" name="step" value="<%= s.id %>">
<% if (s.manual) { const done = s.state === 'done' -%>
<input type="hidden" name="done" value="<%= !done %>">
<button aria-label="<%= done ? 'Mark as not done' : 'Mark as done' %>: <%= s.title %>"><%= done ? 'Mark as not done' : 'Mark as done' %></button>
<% } else { -%>
<button><%= s.state === 'failed' || s.state === 'done' ? 'Send another test bounce' : s.action %></button>
<% } -%>
</form>
<% } -%>
</li>
<% } -%>
</ol>
</section>
<script src="<%= asset('/ses/setup.js') %>" defer></script>
