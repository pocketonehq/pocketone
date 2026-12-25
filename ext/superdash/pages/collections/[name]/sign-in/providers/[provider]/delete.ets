<% const { href } = require('../../../../_private/records'), { count } = require('api'); const { c, p, linked } = data, ui = require('ui') -%>
<%- include('problem') %>
<p>Remove <strong><%= p.displayName || p.name %></strong> from <%= c.name %>, with its client ID and secret? This can't be undone.</p>
<% if (linked) { %><p><%= count(linked, 'account') %> can sign in with it now, and won't be able to. They stay linked, so it works for them again if you add it back.</p><% } -%>
<% if (data.coll.oauth2.enabled && data.coll.oauth2.providers.length === 1) { %><p>It's the only provider, so signing in with OAuth2 is turned off too.</p><% } -%>
<%- ui.confirm({ label: 'Remove provider', danger: true, cancel: href(c, 'sign-in', 'providers', p.name) }) %>
