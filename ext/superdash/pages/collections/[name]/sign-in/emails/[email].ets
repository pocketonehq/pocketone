<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<p class="help">These are filled in, in the subject and the message. {RECORD:*} is any field of the account, such as {RECORD:email}.</p>
<div class="placeholders"><% for (const p of data.placeholders) { %><%- ui.copy(p, 'Copy ' + p) %><% } %></div>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<h2>Send a test</h2>
<form method="post" class="settings">
<%- ui.input({ label: 'To', type: 'email', name: 'to', value: data.to, required: true, help: "It sends the email as it's saved, with made-up values." }) %>
<%- include('result') %>
<%- ui.buttons(ui.button({ label: 'Send test email', icon: 'send', name: 'action', value: 'test', 'data-stay': true })) %>
</form>
<%- include('code') %>
