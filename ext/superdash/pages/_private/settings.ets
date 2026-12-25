<% const { info, values, was } = data.settings, ui = require('ui') -%>
<%- include('problem') %>
<% if (info.description) { %><p><%= info.description %></p><% } -%>
<% if (info.viewPath) { %><p><a href="<%= info.viewPath %>">Open <%= info.viewPath %></a></p><% } -%>
<% if (info.readOnly) { %><p class="muted">Only the host can change these.</p><% } -%>
<%- include('notices') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset<% if (info.readOnly) { %> disabled<% } %>>
<%- include('inputs', { fields: info.fields, values, errors: data.errors }) %>
<%- include('result') %>
<% if (!info.readOnly) { %><div class="bar"><%- ui.button({ label: 'Save', primary: true }) %><% if (info.testable) { %><%- ui.button({ label: 'Test', name: 'action', value: 'test', 'data-stay': true, 'data-show-if': info.testIf || undefined }) %><% } %></div><% } %>
</fieldset>
</form>
