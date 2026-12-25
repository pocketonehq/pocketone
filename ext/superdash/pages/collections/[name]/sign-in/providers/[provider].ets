<% const { href } = require('../../../_private/records'); const { c, name, isNew, values, errors } = data -%>
<%- include('problem') %>
<p class="muted">Register this redirect URL with the provider: <code><%= ctx.app.settings().meta.appURL.replace(/\/$/, '') %>/api/oauth2-redirect</code></p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values, errors }) %>
<div class="bar"><button class="primary"><%= isNew ? 'Add provider' : 'Save' %></button>
<% if (!isNew) { %><a class="button" href="<%= href(c, 'sign-in', 'providers', name, 'delete') %>">Remove provider</a><% } %></div>
</form>
