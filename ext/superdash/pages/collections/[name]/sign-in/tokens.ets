<% const { href } = require('../../_private/records'); const { c } = data -%>
<%- include('problem') %>
<p class="muted">A new duration is for the tokens made from now on.</p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button></div>
</form>
<h2>End every token there is</h2>
<ul>
<% for (const [name, t] of Object.entries(data.tokens)) { %><li><a href="<%= href(c, 'sign-in', 'tokens', name) %>"><%= t.label %></a></li>
<% } -%>
</ul>
