<%
const ui = require('ui')
const part = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors })
-%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>The app</legend>
<%- part('meta.appName', 'meta.appURL') %>
<%- include('notices', { quiet: true }) %>
</fieldset>
<fieldset><legend>This dashboard</legend>
<%- part('meta.accentColor', 'meta.hideControls') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<script src="<%= asset('/application/color.js') %>" defer></script>
