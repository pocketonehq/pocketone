<%# The providers that couldn't be asked for their models: list, from models.ts. %>
<% const ui = require('ui') -%>
<ul>
<% for (const f of list.failed) { %><li><strong><%= f.provider %></strong> didn't list its models: <%= f.error %></li>
<% } -%>
</ul>
<% if (list.setupUrl) { %><%- ui.buttons(ui.button({ label: 'Check your providers', href: list.setupUrl })) %><% } -%>
