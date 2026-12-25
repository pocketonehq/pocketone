<%
const ui = require('ui')
const part = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors })
-%>
<% slot('actions', () => { %><%- ui.button({ label: 'Delete all logs', icon: 'trash-2', href: '/_/logs/delete' }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>What is kept</legend>
<%- part('logs.maxDays', 'logs.minLevel', 'logs.maxDataSize') %>
</fieldset>
<fieldset><legend>What an entry has</legend>
<%- part('logs.logIP', 'logs.logAuthId') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
