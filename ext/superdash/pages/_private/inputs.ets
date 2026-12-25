<%# The inputs of a form: fields (inputs.ts), values, and optional errors by key. A saved secret has values['<key>Set']. %>
<%
const ui = require('ui')
const errors = locals.errors ?? {}
for (const f of fields) {
  if (f.type === 'heading') { %><h2><%= f.label %></h2><% if (f.help) { %><p class="muted"><%= f.help %></p><% } continue }
  const v = values[f.key], saved = f.type === 'secret' && values[f.key + 'Set']
  const o = { label: f.label, name: f.key, help: f.help, error: errors[f.key], required: f.required }
-%>
<div<% if (f.showIf && !saved) { %> data-show-if="<%= f.showIf %>"<% } %>>
<% if (f.type === 'bool') { -%>
<input type="hidden" name="has.<%= f.key %>" value="1">
<%- ui.toggle({ ...o, required: undefined, checked: !!v }) %>
<% } else if (f.type === 'select') { const options = f.options ?? [], at = v ?? '' -%>
<%- ui.select({ ...o, value: at, options: at === '' || options.some((x) => x.value === at) ? options : [...options, { value: at }] }) %>
<% } else if (['textarea', 'code', 'lines'].includes(f.type)) { -%>
<%- ui.textarea({ ...o, rows: 4, placeholder: f.placeholder ?? '', code: f.type === 'code' && (f.code || true), value: f.type === 'lines' ? (v ?? []).join('\n') : v }) %>
<% } else if (f.type === 'secret') { -%>
<%- ui.secret({ ...o, saved, placeholder: f.placeholder }) %>
<% if (saved && !f.required) { %><%- ui.checkbox({ label: 'Remove the saved one' + (f.onRemove ? '. ' + f.onRemove : ''), name: 'remove.' + f.key }) %><% } -%>
<% } else if (f.type === 'readonly') { -%>
<div class="field"><label for="<%= f.key %>"><%= f.label %></label>
<div class="copy"><%- ui.input({ id: f.key, value: v, readonly: true }) %><%- ui.button({ icon: 'copy', title: 'Copy', type: 'button', 'data-copy': v }) %></div>
<% if (f.help) { %><p class="help" id="<%= f.key %>-help"><%= f.help %></p><% } %></div>
<% } else { -%>
<%- ui.input({ ...o, type: f.type, value: v ?? '', placeholder: f.placeholder ?? '', list: f.type === 'color' && f.options ? f.key + '-list' : undefined, ...(f.type === 'number' ? { step: 'any', min: f.min, max: f.max } : {}) }) %>
<% if (f.type === 'color' && f.options) { %><datalist id="<%= f.key %>-list"><% for (const x of f.options) { %><option value="<%= x.value %>"><% } %></datalist><% } -%>
<% } -%>
</div>
<% } -%>
