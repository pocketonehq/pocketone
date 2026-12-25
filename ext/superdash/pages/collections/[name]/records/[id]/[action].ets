<% const { c, rec, action, me } = data, { recordHref } = require('../../../_private/records'), ui = require('ui'), out = action === 'signout' -%>
<%- include('problem') %>
<% if (out) { -%>
<%- include('signout', { name: rec.email || data.name, me }) %>
<% } else { -%>
<p>Send <strong><%= rec.email %></strong> <%= action === 'verify' ? 'an email with a link to verify the address' : 'an email with a link to set a new password' %>?</p>
<% } -%>
<%- ui.confirm({ label: out ? 'Sign out everywhere' + (me ? ' else' : '') : 'Send email', danger: out, icon: out ? undefined : 'send', cancel: recordHref(c, rec.id), fields: out ? {} : { email: rec.email } }) %>
