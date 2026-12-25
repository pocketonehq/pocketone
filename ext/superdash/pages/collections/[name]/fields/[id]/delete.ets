<% const { c, f, n } = data, { records } = require('../../../_private/schema'), { href } = require('../../../_private/records'), ui = require('ui') -%>
<%- include('problem') %>
<p>Delete <strong><%= f.name %></strong> and what <%= n === 1 ? 'the 1 record has' : `all ${records(n)} have` %> in it? This can't be undone.</p>
<% if (data.usingNames.length) { %><p>This also deletes the <%= data.usingNames.length === 1 ? 'index' : 'indexes' %> on it: <%= data.usingNames.join(', ') %>.</p><% } -%>
<%- ui.confirm({ label: 'Delete field', danger: true, cancel: href(c, 'fields', f.id) }) %>
