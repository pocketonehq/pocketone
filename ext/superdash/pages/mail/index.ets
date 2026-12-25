<%
const ui = require('ui')
const part = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors })
-%>
<% slot('actions', () => { %><%- ui.button({ label: 'Send a test email', icon: 'send', href: '/_/mail/test' }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>Sender</legend>
<%- part('meta.senderName', 'meta.senderAddress') %>
</fieldset>
<fieldset><legend>Server</legend>
<%- part('smtp.enabled', 'smtp.host', 'smtp.port', 'smtp.username', 'smtp.password', 'smtp.tls', 'smtp.authMethod', 'smtp.localName') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<%- include('notices') %>
