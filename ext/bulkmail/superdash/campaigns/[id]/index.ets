<% const { fields, values, errors } = data, ui = require('ui'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<fieldset><legend>Campaign</legend>
<%- inputs('name', 'topic', 'new_topic') %>
</fieldset>
<fieldset><legend>Message</legend>
<%- inputs('subject', 'html') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Save and preview', icon: 'eye', name: 'action', value: 'preview' })) %>
</fieldset>
</form>
