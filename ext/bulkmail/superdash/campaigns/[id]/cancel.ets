<% const { c, waiting, r } = data, { count, date } = require('api'), { campaignHref } = require('../../_private/mail'), people = (n) => count(n, 'person', 'people') -%>
<%- include('problem') %>
<% if (data.can) { -%>
<p>Cancel <strong><%= c.name %></strong>? This can't be undone.</p>
<ul>
<li><%= people(c.sent) %> had it already.</li>
<% if (c.queued) { %><li><strong><%= people(c.queued) %></strong> in the queue won't get it.</li><% } -%>
<% if (waiting) { %><li>The run <%= waiting.scheduled_at ? `planned for ${date(waiting.scheduled_at).slice(0, 16)} UTC` : 'that was waiting' %> won't be sent<% if (r) { %>. It reaches <strong><%= people(r.count) %></strong> as of now<% } %>.</li><% } -%>
<li>No more runs are scheduled.</li>
</ul>
<% } -%>
<form method="post" class="bar"><% if (data.can) { %><button class="danger">Cancel campaign</button><% } %>
<a class="button" href="<%= campaignHref(c.id) %>">Back</a></form>
