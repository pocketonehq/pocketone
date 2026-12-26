<%
const ui = require('ui')
const part = (fields) => include('inputs', { fields, values: data.values, errors: data.errors })
-%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>Automatic backups</legend>
<%- part(data.schedule) %>
<div role="group" aria-label="Schedules to pick from, at 00:00">
<%- ui.buttons(...data.presets.map((p) => ui.button({ label: p.label, small: true, type: 'button', 'data-cron': p.cron }))) %>
</div>
<%- ui.details('What a schedule can be', ui.html('<p>Minute, hour, day of the month, month and day of the week, such as <code>30 2 * * 1-5</code>: Monday to Friday at 02:30. Lists, steps, ranges and @yearly, @annually, @monthly, @weekly, @daily, @midnight and @hourly work too. Times are in UTC, unless the app sets another time zone.</p>')) %>
<%- part(data.keep) %>
</fieldset>
<fieldset><legend>Storage</legend>
<p><small>Without S3, backups are kept in the app's data folder.</small></p>
<%- part(data.storage) %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<% if (data.testable) { -%>
<form method="post" class="settings">
<h2>Test the storage</h2>
<p><small>Writes a small file to the saved bucket and deletes it again.</small></p>
<%- include('result') %>
<%- ui.buttons(ui.button({ label: 'Test connection', icon: 'plug-zap', name: 'action', value: 'test', 'data-stay': true })) %>
</form>
<% } -%>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
