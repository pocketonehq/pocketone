<%# Shows the system collections or leaves them out: data.system. %>
<% const { link } = require('api'), ui = require('ui') -%>
<%- ui.button({ label: (data.system ? 'Hide' : 'Show') + ' system collections', icon: data.system ? 'eye-off' : 'eye', href: link(ctx, { system: data.system ? '' : 1 }) }) %>
