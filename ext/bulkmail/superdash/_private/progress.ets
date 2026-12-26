<%# How far a campaign or a run is (of): its numbers once it has any, and why it stopped. %>
<% const { bar, minute, numbers, when } = require('./bits'), ui = require('ui') -%>
<div id="status" data-live="<%= { sending: 4, scheduled: 30 }[of.status] %>">
<% if (of.status_reason) { %><%- ui.notice(of.status === 'paused' ? 'warn' : 'info', of.status_reason) %><% } -%>
<% if (of.started_at || of.sent + of.queued + of.skipped + of.failed) { -%>
<%- numbers(of) %>
<% if (of.status === 'sending') { %><%- bar(of) %><% } -%>
<% } -%>
<% const times = of.name ? [] : [of.scheduled_at && !of.started_at && 'Goes out ' + minute(of.scheduled_at), of.started_at && 'Started ' + minute(of.started_at), of.finished_at && 'Finished ' + minute(of.finished_at)].filter(Boolean) -%>
<p class="muted"><% if (of.name) { %><%- when(of) %><% } else { %><%= times.join('. ') %><% } %></p>
</div>
