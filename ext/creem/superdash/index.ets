<%
const { info, values, was } = data.settings, ui = require('ui')
const only = (...keys) => ({ fields: info.fields.filter((f) => keys.includes(f.key)), values, errors: data.errors })
const off = info.readOnly ? ' disabled' : ''
-%>
<% const inTheirs = () => { -%>
<% if (data.webhook) { -%>
<p>In Creem, under <strong>Developers → Webhooks</strong>, add a webhook with this address:</p>
<%- ui.code(data.webhook) %>
<details><summary>The <%= data.events.length %> events to turn on for it</summary>
<%- ui.code(data.events.join('\n')) %>
</details>
<% } else { -%>
<p>The webhook's address comes from the Billing extension, which isn't in this app's build. Creem needs it to sell.</p>
<% } -%>
<% } -%>
<%- include('problem') %>
<% if (info.readOnly) { %><p class="muted">Only the host can change these.</p><% } -%>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset<%= off %>><legend>1. Your key</legend>
<p>Copy it from <strong>Developers</strong> in Creem.</p>
<%- include('inputs', only('apiKey')) %>
</fieldset>
<fieldset<%= off %>><legend>2. A webhook, which tells this app who paid</legend>
<% if (values.webhookSecretSet) { -%>
<details><summary>Its address and events</summary>
<% inTheirs() -%>
</details>
<% } else { inTheirs() -%>
<p>Then copy its secret here:</p>
<% } -%>
<%- include('inputs', only('webhookSecret')) %>
</fieldset>
<%- include('result') %>
<% if (!info.readOnly) { %><div class="bar"><%- ui.button({ label: 'Save', primary: true }) %><%- ui.button({ label: 'Test the key', name: 'action', value: 'test', 'data-stay': true }) %></div><% } %>
</form>
