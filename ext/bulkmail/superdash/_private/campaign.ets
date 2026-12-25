<%# The top of a campaign's tabs: its status and what can be done with it. bulkmail.js keeps both fresh while it sends. %>
<% const { c, waiting } = data, { badge, bar, progress, schedule } = require('./bits'), { campaignHref } = require('./mail')
const to = (page) => campaignHref(c.id, page)
const later = c.status === 'draft' && c.scheduled_at && new Date(c.scheduled_at.replace(' ', 'T')) > new Date()
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<div id="status" data-live="<%= { sending: 4, scheduled: 30 }[c.status] %>">
<p><%- badge(c.status) %> <%- progress(c) %><% if (c.status_reason) { %>. <%= c.status_reason %><% } %></p>
<%- bar(c) %>
<p class="muted"><%- schedule(c) %></p>
</div>
<form method="post" class="bar" id="actions" data-live>
<% if (c.status === 'draft' || c.status === 'done') { %><a class="button primary" href="<%= to('send') %>"><%= later ? 'Schedule' : c.status === 'done' ? 'Send to new matches' : 'Send' %></a><% } -%>
<% if (c.status === 'sending' || c.status === 'scheduled') { %><button name="action" value="pause">Pause</button><% } -%>
<% if (waiting) { %><a class="button primary" href="<%= to('send') %>">Resume</a><% } else if (c.status === 'paused') { %><button class="primary" name="action" value="resume">Resume</button><% } -%>
<% if (['sending', 'scheduled', 'paused'].includes(c.status)) { %><a class="button" href="<%= to('cancel') %>">Cancel campaign</a><% } -%>
<button name="action" value="duplicate">Duplicate</button>
<% if (c.status === 'sending') { %><button type="button" disabled title="Pause or cancel it to delete it">Delete</button><% } else { %><a class="button" href="<%= to('delete') %>">Delete</a><% } %>
</form>
<%- include('problem') %>
<% if (data.locked && data.fields) { %><p class="muted"><%= data.locked %></p><% } -%>
