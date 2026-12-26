<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/llm/style.css') %>">
<% if (data.types) { -%>
<%- ui.lead('Which company runs the models?') %>
<ul class="llm-types">
<% for (const t of data.types) { %><li><a href="?type=<%= t.type %>"><strong><%= t.title %></strong><small><%= t.about %></small></a></li>
<% } -%>
</ul>
<% } else { const { type, old, errors, values } = data, less = data.fields.filter((f) => f.less) -%>
<p class="lead"><%= type.about %> <a href="?type=">Choose another</a></p>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="type" value="<%= type.type %>">
<% if (old) { %><input type="hidden" name="was" value="<%= data.was %>"><% } %>
<%- include('inputs', { fields: data.fields.filter((f) => !f.less), values, errors }) %>
<% if (less.length) { %><details<% if (less.some((f) => values[f.key])) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', { fields: less, values, errors }) %>
</details><% } -%>
<%- include('result') %>
<%- ui.buttons(ui.button({ label: old ? 'Save' : 'Add provider', primary: true }), ui.button({ label: 'Test', icon: 'plug-zap', name: 'action', value: 'test', 'data-stay': true }), ui.button({ label: 'Cancel', href: '/_/llm/providers', 'data-back': true })) %>
</form>
<% } -%>
