<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<h2>Automatic backups</h2>
<%- include('inputs', { fields: data.schedule, values: data.values, errors: data.errors }) %>
<div class="bar" role="group" aria-label="Schedules to pick from"><% for (const p of data.presets) { %><button type="button" data-cron="<%= p.cron %>"><%= p.label %></button> <% } %></div>
<%- include('inputs', { fields: data.rest, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button></div>
</form>
<% if (data.testable) { -%>
<form method="post" class="settings">
<h2>Test the storage</h2>
<p class="muted">Writes a small file to the saved bucket and deletes it again.</p>
<%- include('result') %>
<div class="bar"><button name="action" value="test" data-stay>Test connection</button></div>
</form>
<% } -%>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
