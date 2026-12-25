<% const { c, rec, action, me } = data, { recordHref } = require('../../../_private/records') -%>
<%- include('problem') %>
<% if (action === 'signout') { -%>
<%- include('signout', { name: rec.email || data.name, me }) %>
<% } else { -%>
<p>Send <strong><%= rec.email %></strong> <%= action === 'verify' ? 'an email with a link to verify the address' : 'an email with a link to set a new password' %>?</p>
<% } -%>
<form method="post" class="bar"><% if (action !== 'signout') { %><input type="hidden" name="email" value="<%= rec.email %>"><% } %>
<button class="<%= action === 'signout' ? 'danger' : 'primary' %>"><%= action === 'signout' ? 'Sign out everywhere' + (me ? ' else' : '') : 'Send email' %></button> <a class="button" href="<%= recordHref(c, rec.id) %>">Cancel</a></form>
