<% const { href } = require('../../_private/records'); const { c, search } = data -%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<div class="bar"><form role="search"><input type="search" name="q" value="<%= search %>" placeholder="Search" aria-label="Search providers"><button>Search</button></form>
<% if (search) { %><a href="<%= href(c, 'sign-in', 'new-provider') %>">Clear</a><% } %></div>
<% if (!data.providers.length) { %><p class="muted">No providers found.</p><% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Provider</th><th scope="col">Name in the API</th></tr></thead>
<tbody>
<% for (const p of data.providers) { -%>
<tr><td><% if (p.logo) { %><img class="provider" src="<%= p.logo %>" alt=""><% } %><a href="<%= href(c, 'sign-in', 'providers', p.name) %>"><%= p.label %></a></td><td><%= p.name %></td></tr>
<% } -%>
</tbody></table></div>
<% } -%>
