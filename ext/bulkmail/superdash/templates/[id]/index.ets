<% const { fields, values, errors } = data, ui = require('ui'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('template') %>
<p>Code sends it, usually from a hook in <code>pb_hooks</code>:</p>
<%- ui.code(`$bulkmail.send(${JSON.stringify(data.t.name)}, {
  to: e.record,           // or "ann@example.com", or { collection: "users", filter: "team = {:t}", params: { t } }
  key: e.record.id,       // once for each key and address
  vars: { name: "..." },  // {{name}} in the subject and body
  hold: "10m",            // optional: time to cancel a mistake
})`) %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>Mail template</legend>
<%- inputs('name', 'topic', 'new_topic') %>
</fieldset>
<fieldset><legend>Message</legend>
<%- inputs('subject', 'html', 'vars') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
