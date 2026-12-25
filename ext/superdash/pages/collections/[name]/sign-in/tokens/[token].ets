<% const { href } = require('../../../_private/records'); const { c, token } = data, ui = require('ui') -%>
<%- include('problem') %>
<p>End every <%= token.label.toLowerCase() %> token of <strong><%= c.name %></strong> made so far? This can't be undone.</p>
<p><%= token.ends %><% if (data.mine) { %> You stay signed in here, in this browser.<% } %></p>
<%- ui.confirm({ label: 'End every token', danger: true, cancel: href(c, 'sign-in', 'tokens') }) %>
