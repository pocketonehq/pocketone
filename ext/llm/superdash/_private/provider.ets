<% const ui = require('ui') -%>
<% if (data.types) { -%>
<p>Which type of provider is it?</p>
<%- ui.table({ columns: ['Type', 'What it offers'], rows: data.types.map((t) => [ui.link(t.title, '?type=' + t.type), t.about]) }) %>
<% } else { const { type, old } = data -%>
<%- include('problem') %>
<p><strong><%= type.title %></strong> (<a href="?type=">change the type</a>)</p>
<p><%= type.about %></p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="type" value="<%= type.type %>">
<% if (old) { %><input type="hidden" name="was" value="<%= data.was %>"><% } %>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Test', icon: 'plug-zap', name: 'action', value: 'test', 'data-stay': true }), ui.button({ label: 'Cancel', href: '/_/llm/providers' })) %>
</form>
<% } -%>
