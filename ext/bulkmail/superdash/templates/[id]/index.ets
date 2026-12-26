<% const { fields, values, errors } = data, ui = require('ui'), { templateHref } = require('../../_private/mail'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('template') %>
<form method="post" data-unsaved class="write">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset>
<%- inputs('subject', 'html') %>
<%- ui.details('What you can put in the message', ui.list([
  [ui.mono('{{record.name}}'), "The reader's own name. Any field of their record works."],
  [ui.mono('{{email}}'), 'The address it goes to.'],
  [ui.mono('{{if record.name}}…{{else}}…{{end}}'), 'One text or another.'],
  [ui.mono('{{talk}}'), 'A value your code sends along, or its default below.'],
])) %>
<details<% if (errors.vars) { %> open<% } %>><summary>Default values</summary><%- inputs('vars') %></details>
<fieldset><legend>Name and topic</legend>
<%- inputs('name') %>
<%- include('topic', { fields, values, errors }) %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Save and preview', icon: 'eye', name: 'action', value: 'preview', 'data-then': true })) %>
</fieldset>
</form>
<a hidden data-panel="wide" data-open="preview" href="<%= templateHref(data.t.id, 'preview') %>">Preview</a>
<details<% if (!data.sent) { %> open<% } %>><summary>Send it from your code</summary>
<p class="muted">Usually from a hook in <code>pb_hooks</code>.</p>
<%- ui.code(`$bulkmail.send(${JSON.stringify(data.t.name)}, {
  to: e.record,           // or "ann@example.com", or { collection: "users", filter: "team = {:t}", params: { t } }
  key: e.record.id,       // once for each key and address
  vars: { name: "..." },  // {{name}} in the subject and message
  hold: "10m",            // optional: time to cancel a mistake
})`) %>
</details>
<%- include('code') %>
