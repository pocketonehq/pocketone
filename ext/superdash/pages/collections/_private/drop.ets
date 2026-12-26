<% const { c, whole, n } = data, { records } = require('./schema'), { href } = require('./records'), ui = require('ui') -%>
<%- include('problem') %>
<p><% if (c.view) { %>Delete the view <strong><%= c.name %></strong>? The records it shows stay in their own collections.<% } else { %>Delete <% if (whole) { %>the collection <strong><%= c.name %></strong> with its <%= records(n) %><% } else { %>all <%= records(n) %> of <strong><%= c.name %></strong><% } %> and their files? This can't be undone.<% if (!whole) { %> Records that point to them may be deleted too, when their relation is set to.<% } } %></p>
<form method="post">
<%- ui.field({ label: ['Type ', ui.html('<strong>'), c.name, ui.html('</strong>'), ' to go on'], id: 'name' }, ui.input({ name: 'name', required: true, autofocus: true, autocomplete: 'off', spellcheck: 'false' })) %>
<%- ui.buttons(ui.button({ label: whole ? 'Delete collection' : `Delete ${records(n)}`, danger: true }), ui.button({ label: 'Cancel', href: href(c, 'schema'), 'data-back': true })) %>
</form>
