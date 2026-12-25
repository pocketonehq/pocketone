<%# The providers that couldn't be asked for their models: list, from models.ts. %>
<ul>
<% for (const f of list.failed) { %><li><strong><%= f.provider %></strong> didn't list its models: <%= f.error %></li>
<% } -%>
</ul>
<% if (list.setupUrl) { %><a class="button" href="<%= list.setupUrl %>">Check your providers</a><% } -%>
