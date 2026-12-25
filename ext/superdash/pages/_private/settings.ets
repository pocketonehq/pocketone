<% const { info, values } = data.settings -%>
<p><%= info.description %></p>
<% if (info.viewPath) { %><p><a href="<%= info.viewPath %>">Open <%= info.viewPath %></a></p><% } %>
<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p><% } %>
<form method="post" class="settings">
<fieldset<% if (info.readOnly) { %> disabled<% } %>>
<% for (const f of info.fields) {
  const v = values[f.key]
  const attrs = `id="${f.key}" name="${f.key}"` + (f.help ? ` aria-describedby="${f.key}-help"` : '') + (f.required ? ' required' : '')
-%>
<% if (f.type === 'bool') { -%>
<label class="check"><input type="checkbox" <%- attrs %><% if (v) { %> checked<% } %>> <%= f.label %></label>
<% } else { -%>
<label for="<%= f.key %>"><%= f.label %></label>
<% if (f.type === 'select') { -%>
<select <%- attrs %>>
<% for (const o of f.options) { %><option value="<%= o.value %>"<% if (o.value === v) { %> selected<% } %>><%= o.label %></option><% } %>
</select>
<% } else if (f.type === 'textarea') { -%>
<textarea <%- attrs %> rows="4" placeholder="<%= f.placeholder %>">
<%= v %></textarea>
<% } else if (['text', 'url', 'number'].includes(f.type)) { -%>
<input type="<%= f.type %>" <%- attrs %> value="<%= v %>" placeholder="<%= f.placeholder %>">
<% } else { throw new Error(`settings: a ${f.type} field can't be shown yet`) } -%>
<% } -%>
<% if (f.help) { %><p class="muted help" id="<%= f.key %>-help"><%= f.help %></p><% } %>
<% } -%>
<% if (!info.readOnly) { %><button class="primary">Save</button><% } %>
</fieldset>
</form>
