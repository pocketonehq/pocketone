<% if (data.types) { -%>
<p>Which type of provider is it?</p>
<div class="scroll"><table>
<thead><tr><th scope="col">Type</th><th scope="col">What it offers</th></tr></thead>
<tbody>
<% for (const t of data.types) { %><tr><td><a href="?type=<%= t.type %>"><%= t.title %></a></td><td><%= t.about %></td></tr>
<% } -%>
</tbody></table></div>
<% } else { const { type, old } = data -%>
<%- include('problem') %>
<p><strong><%= type.title %></strong> (<a href="?type=">change the type</a>)</p>
<p class="muted"><%= type.about %></p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="type" value="<%= type.type %>">
<% if (old) { %><input type="hidden" name="was" value="<%= data.was %>"><% } %>
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<div class="bar"><button class="primary">Save</button><button name="action" value="test" data-stay>Test</button> <a class="button" href="/_/llm/providers">Cancel</a></div>
</form>
<% } -%>
