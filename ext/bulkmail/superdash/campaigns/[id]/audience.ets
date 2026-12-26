<% const { fields, values, errors } = data, ui = require('ui'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" data-unsaved class="audience" data-addresses="<%= JSON.stringify(data.addresses) %>">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- inputs('by') %>
<div class="for-filter"><%- inputs('collection', 'filter', 'email_field') %></div>
<div class="for-sql"><%- inputs('sql') %></div>
</fieldset>
<%- include('result') %>
<%- ui.buttons(
  data.draft ? ui.button({ label: 'Next: send', primary: true, name: 'action', value: 'next' }) : '',
  ui.button({ label: 'Save', primary: !data.draft, disabled: !!data.locked }),
  ui.button({ label: 'Count recipients', icon: 'users', name: 'action', value: 'count', 'data-stay': true })) %>
</form>
