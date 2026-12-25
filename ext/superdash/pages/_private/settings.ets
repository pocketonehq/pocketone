<% const { info, values, was } = data.settings -%>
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
<% if (!info.readOnly) { %><div class="bar"><button class="primary">Save</button><% if (info.testable) { %><button name="action" value="test" data-stay<% if (info.testIf) { %> data-show-if="<%= info.testIf %>"<% } %>>Test</button><% } %></div><% } %>
</fieldset>
</form>
