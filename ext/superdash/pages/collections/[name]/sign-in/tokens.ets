<% const { href } = require('../../_private/records'); const { c } = data, ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<%- include('problem') %>
<%- ui.lead('How long a token works after it was made. A change is for the ones made from now on.') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<details><summary>End every token there is</summary>
<ul class="ends">
<% for (const [name, t] of Object.entries(data.tokens)) { %><li><%- ui.button({ label: t.label + '…', small: true, href: href(c, 'sign-in', 'tokens', name) }) %></li>
<% } -%>
</ul></details>
