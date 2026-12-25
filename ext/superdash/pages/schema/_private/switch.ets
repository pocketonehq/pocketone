<%# Shows the system collections or leaves them out: data.system. %>
<% const { link } = require('api') -%>
<a class="button" href="<%= link(ctx, { system: data.system ? '' : 1 }) %>"><%= data.system ? 'Hide' : 'Show' %> system collections</a>
