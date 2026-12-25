<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<div class="bar"><%- include('switch') %>
<span class="zoom" hidden><button type="button" data-zoom="0.8" aria-label="Zoom out">−</button> <button type="button" data-zoom="1.25" aria-label="Zoom in">+</button> <button type="button" data-zoom="fit">Fit</button></span></div>
<% if (data.drawing.tables.length) { -%>
<div class="diagram" tabindex="0" role="region" aria-label="Diagram of the collections"><%- require('./_private/drawing')(data) %></div>
<p class="muted">Each line goes from a relation to the collection it points to. A collection's name opens its fields.</p>
<script src="<%= asset('/schema/diagram.js') %>" defer></script>
<% } else { -%>
<p>The app has no collections of its own yet. <a href="/_/collections/new-collection">Add one</a>.</p>
<% } -%>
