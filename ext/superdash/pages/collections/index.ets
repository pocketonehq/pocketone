<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<div class="bar"><input type="search" data-find placeholder="Find a collection" aria-label="Find a collection" autocomplete="off" hidden>
<% if (!data.locked) { %><a class="button primary" href="/_/collections/new-collection">New collection</a><% } %></div>
<% for (const { heading, rows, pins } of data.groups) { if (!rows.length && !pins) continue -%>
<section class="group-of<% if (pins) { %> pins<% } %>"<% if (pins) { %> hidden<% } %>>
<% if (heading) { %><h2><%= heading %></h2><% } %>
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Type</th></tr></thead>
<tbody>
<% for (const c of rows) { -%>
<tr data-id="<%= c.id %>"><td><a href="/_/collections/<%= c.name %>"><%= c.name %></a></td><td><%= c.type %><% if (data.noProviders(c)) { %> <a class="warning" href="/_/collections/<%= c.name %>/sign-in">OAuth2 is on without a provider</a><% } %></td></tr>
<% } -%>
</tbody></table></div></section>
<% } -%>
<p class="none" hidden>No collection has that in its name, type or id.</p>
<script src="<%= asset('/collections/collections.js') %>" defer></script>
