<% const { href } = require('../../_private/records'); const { c } = data, ui = require('ui') -%>
<%- include('problem') %>
<p>A new duration is for the tokens made from now on.</p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<h2>End every token there is</h2>
<ul>
<% for (const [name, t] of Object.entries(data.tokens)) { %><li><a href="<%= href(c, 'sign-in', 'tokens', name) %>"><%= t.label %></a></li>
<% } -%>
</ul>
