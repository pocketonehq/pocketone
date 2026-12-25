<% const { href } = require('../../../_private/records'); const { c, token } = data -%>
<%- include('problem') %>
<p>End every <%= token.label.toLowerCase() %> token of <strong><%= c.name %></strong> made so far? This can't be undone.</p>
<p><%= token.ends %><% if (data.mine) { %> You stay signed in here, in this browser.<% } %></p>
<form method="post" class="bar"><button class="danger">End every token</button> <a class="button" href="<%= href(c, 'sign-in', 'tokens') %>">Cancel</a></form>
