<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<% slot('actions', () => { %><%- include('switch') %><% }) -%>
<%- ui.toolbar(ui.spacer,
  ui.button({ icon: 'zoom-out', title: 'Zoom out', type: 'button', 'data-zoom': '0.8', hidden: true }),
  ui.button({ icon: 'zoom-in', title: 'Zoom in', type: 'button', 'data-zoom': '1.25', hidden: true }),
  ui.button({ label: 'Fit', icon: 'maximize', type: 'button', 'data-zoom': 'fit', hidden: true })) %>
<% if (data.drawing.tables.length) { -%>
<div class="diagram" tabindex="0" role="region" aria-label="Diagram of the collections"><%- require('./_private/drawing')(data) %></div>
<p><small>Each line goes from a relation to the collection it points to. A collection's name opens its fields.</small></p>
<script src="<%= asset('/schema/diagram.js') %>" defer></script>
<% } else { -%>
<%- ui.empty({ title: 'The app has no collections of its own yet.', icon: 'database' }, ui.button({ label: 'Add one', icon: 'plus', href: '/_/collections/new-collection' })) %>
<% } -%>
