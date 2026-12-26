<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<% if (data.drawing.tables.length) { -%>
<div class="canvas">
<div class="diagram" tabindex="0" role="region" aria-label="Diagram of the collections"><%- require('./_private/drawing')(data) %></div>
<div class="over-system"><%- include('switch') %></div>
<p class="over-help"><small>Each line goes from a relation to the collection it points to. A collection's name opens its fields.</small></p>
<div class="over-zoom"><%- ui.button({ icon: 'zoom-out', title: 'Zoom out', type: 'button', 'data-zoom': '0.8', hidden: true }) %><%- ui.button({ icon: 'zoom-in', title: 'Zoom in', type: 'button', 'data-zoom': '1.25', hidden: true }) %><%- ui.button({ icon: 'maximize', title: 'Show all of it', type: 'button', 'data-zoom': 'fit', hidden: true }) %></div>
</div>
<script src="<%= asset('/schema/diagram.js') %>" defer></script>
<% } else { -%>
<div class="beside"><%- include('switch') %></div>
<%- ui.empty({ title: 'The app has no collections of its own yet.', icon: 'database' }, ui.button({ label: 'Add one', icon: 'plus', href: '/_/collections/new-collection' })) %>
<% } -%>
