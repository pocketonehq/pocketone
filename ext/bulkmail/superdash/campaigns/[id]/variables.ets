<% const ui = require('ui') -%>
<%- include('campaign') %>
<p>Values every message can use as <code>{{name}}</code>. An SQL variable is a read-only SELECT, such as <code>SELECT COUNT(*) AS value FROM users</code>. It runs once, when sending starts, and the variable is its first row's <code>value</code> column. To remove a variable, clear its name and value.</p>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<% for (const [i, v] of [...data.rows, { name: '', type: 'text', value: '' }].entries()) { -%>
<fieldset class="variable"><legend><%= v.name || 'New variable' %></legend>
<div class="variable-head">
<%- ui.input({ label: 'Name', name: 'name', id: 'name-' + i, value: v.name, placeholder: 'promo', autocomplete: 'off', spellcheck: 'false' }) %>
<%- ui.select({ label: 'Type', name: 'type', id: 'type-' + i, value: v.type, options: [{ value: 'text', label: 'Text' }, { value: 'number', label: 'Number' }, { value: 'sql', label: 'SQL' }, { value: 'json', label: 'JSON' }] }) %>
</div>
<%- ui.textarea({ label: 'Value', name: 'value', id: 'value-' + i, value: v.value, rows: 1, spellcheck: 'false' }) %>
</fieldset>
<% } -%>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Another variable', icon: 'plus', type: 'button', 'data-more': '.variable', hidden: true })) %>
</fieldset>
</form>
