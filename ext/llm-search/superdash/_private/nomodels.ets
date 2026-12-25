<%# What's missing while there's no model to choose: list (models.ts), what (embedding or text), then (what waits for one).
    No icons: a page also loads this on its own (notice.ts), without the drawings. %>
<% const ui = require('ui') -%>
<% if (!list.models.length) { -%>
<% if (list.error) { -%>
<%- ui.notice('bad', `The ${what} models couldn't be listed: ${list.error}.`) %>
<% } else if (list.failed.length) { -%>
<div role="alert">
<p>There are no <%= what %> models to choose from now. <%= then %></p>
<%- include('failures', { list }) %>
</div>
<% } else { -%>
<%- ui.notice('warn', `There are no ${what} models to choose from yet. Add an AI provider that has them. ${then}`,
  list.setupUrl ? ui.buttons(ui.button({ label: 'Add a provider', href: list.setupUrl })) : '') %>
<% } -%>
<% } -%>
