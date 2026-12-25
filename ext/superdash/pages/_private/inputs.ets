<%# The inputs of a form: fields (inputs.ts), values, and optional errors by key. A saved secret has values['<key>Set']. %>
<%
const errors = locals.errors ?? {}
for (const f of fields) {
  if (f.type === 'heading') { %><h2><%= f.label %></h2><% if (f.help) { %><p class="muted"><%= f.help %></p><% } continue }
  const v = values[f.key], error = errors[f.key], saved = f.type === 'secret' && values[f.key + 'Set']
  const by = [f.help && f.key + '-help', error && f.key + '-error'].filter(Boolean).join(' ')
  const attrs = `id="${f.key}" name="${f.key}"` + (by ? ` aria-describedby="${by}"` : '') + (error ? ' aria-invalid="true"' : '') + (f.required && !saved ? ' required' : '')
-%>
<div<% if (f.showIf && !saved) { %> data-show-if="<%= f.showIf %>"<% } %>>
<% if (f.type === 'bool') { -%>
<input type="hidden" name="has.<%= f.key %>" value="1">
<label class="check"><input type="checkbox" <%- attrs %><% if (v) { %> checked<% } %>> <%= f.label %></label>
<% } else { -%>
<label for="<%= f.key %>"><%= f.label %></label>
<% if (f.type === 'select') { const options = f.options ?? [], at = v ?? '' -%>
<select <%- attrs %>>
<% for (const o of at === '' || options.some((o) => o.value === at) ? options : [...options, { value: at }]) { %><option value="<%= o.value %>"<% if (o.value === at) { %> selected<% } %>><%= o.label || o.value %></option><% } %>
</select>
<% } else if (['textarea', 'code', 'lines'].includes(f.type)) { -%>
<textarea <%- attrs %> rows="4" placeholder="<%= f.placeholder %>"<% if (f.type === 'code') { %> class="code" spellcheck="false"<% if (f.code) { %> data-code="<%= f.code %>"<% } } %>>
<%= f.type === 'lines' ? (v ?? []).join('\n') : v %></textarea>
<% } else if (f.type === 'secret') { -%>
<input type="password" <%- attrs %> autocomplete="new-password" placeholder="<%= saved ? 'Set. Type to replace it.' : f.placeholder || 'Not set' %>">
<% if (saved && !f.required) { %><label class="check"><input type="checkbox" name="remove.<%= f.key %>"> Remove the saved one<% if (f.onRemove) { %>. <%= f.onRemove %><% } %></label><% } -%>
<% } else if (f.type === 'readonly') { -%>
<div class="copy"><input id="<%= f.key %>" value="<%= v %>" readonly><button type="button" data-copy="<%= v %>">Copy</button></div>
<% } else { -%>
<input type="<%= f.type %>" <%- attrs %> value="<%= v %>" placeholder="<%= f.placeholder %>"<% if (f.type === 'color' && f.options) { %> list="<%= f.key %>-list"<% } %><% if (f.type === 'number') { %> step="any"<% if (f.min !== undefined) { %> min="<%= f.min %>"<% } if (f.max !== undefined) { %> max="<%= f.max %>"<% } } %>>
<% if (f.type === 'color' && f.options) { %><datalist id="<%= f.key %>-list"><% for (const o of f.options) { %><option value="<%= o.value %>"><% } %></datalist><% } -%>
<% } } -%>
<% if (f.help) { %><p class="muted help" id="<%= f.key %>-help"><%= f.help %></p><% } -%>
<% if (error) { %><p class="wrong" id="<%= f.key %>-error"><%= error %></p><% } -%>
</div>
<% } -%>
