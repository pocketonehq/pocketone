<% const { date } = require('api') -%>
<p>These accounts can do everything in this app.</p>
<div class="bar"><a class="button primary" href="/_/superusers/new">Add superuser</a> <a class="button" href="/_/collections/_superusers/sign-in">Sign-in options</a></div>
<div class="scroll"><table>
<thead><tr><th scope="col">Email</th><th scope="col">Added (UTC)</th></tr></thead>
<tbody>
<% for (const s of data.superusers) { -%>
<tr><td><a href="/_/superusers/<%= s.id %>"><%= s.email %></a><% if (s.id === ctx.auth.id) { %> <span class="muted">(you)</span><% } %></td><td class="line"><%= date(s.created) %></td></tr>
<% } -%>
</tbody></table></div>
