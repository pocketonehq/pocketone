<%
const ui = require('ui')
const part = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors })
-%>
<% slot('actions', () => { %><%- ui.button({ label: 'Send a test email', icon: 'send', href: '/_/mail/test', 'data-panel': true }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>Sender</legend>
<%- part('meta.senderName', 'meta.senderAddress') %>
</fieldset>
<fieldset><legend>Server</legend>
<%- part('smtp.enabled', 'smtp.host', 'smtp.port', 'smtp.username', 'smtp.password') %>
<div data-show-if="smtp.enabled">
<details<% if (['smtp.tls', 'smtp.authMethod', 'smtp.localName'].some((k) => data.errors[k])) { %> open<% } %>><summary>More options</summary>
<%- part('smtp.tls', 'smtp.authMethod', 'smtp.localName') %>
</details></div>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<%- include('notices') %>
