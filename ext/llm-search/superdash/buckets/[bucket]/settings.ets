<% const { href } = require('buckets'), ui = require('ui'), { fields, values, errors } = data, limits = (f) => f.key.startsWith('max') -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: fields.filter((f) => !limits(f)), values, errors }) %>
<h2>Limits</h2>
<%- include('inputs', { fields: fields.filter(limits), values, errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name), 'data-back': true })) %>
</form>
