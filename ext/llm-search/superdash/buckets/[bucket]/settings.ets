<% const { href } = require('buckets'), ui = require('ui'), { fields, values, errors } = data, limits = (f) => f.key.startsWith('max') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: fields.filter((f) => !limits(f)), values, errors }) %>
<fieldset><legend>Limits</legend>
<%- include('inputs', { fields: fields.filter(limits), values, errors }) %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<hr>
<%- ui.buttons(ui.button({ label: 'Delete bucket', icon: 'trash-2', href: href(data.b.name, 'delete') })) %>
