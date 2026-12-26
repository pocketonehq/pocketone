<% const { rec, action, me } = data, out = action === 'signout' -%>
<%- include('problem') %>
<% if (out) { -%>
<%- include('signout', { name: rec.email || data.name, me }) %>
<% } else { -%>
<p>Send <strong><%= rec.email %></strong> <%= action === 'verify' ? 'an email with a link to verify the address' : 'an email with a link to set a new password' %>?</p>
<% } -%>
<%- include('ask', { label: out ? 'Sign out everywhere' + (me ? ' else' : '') : 'Send email', danger: out, icon: out ? undefined : 'send', cancel: data.about, fields: out ? {} : { email: rec.email } }) %>
