<% const { fields, values, errors } = data, ui = require('ui'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" data-unsaved class="schedule">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<fieldset><legend>When</legend>
<%- inputs('scheduled_at', 'repeat_days') %>
<div class="for-repeat"><%- inputs('repeat_until') %></div>
</fieldset>
<fieldset><legend>Speed</legend>
<%- inputs('rate_per_sec') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</fieldset>
</form>
