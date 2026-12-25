<% const { list, r } = data, { listHref } = require('../../../_private/lists'), byTopic = list.name === 'topics' -%>
<%- include('problem') %>
<p><% if (byTopic) { %>Subscribe <strong><%= r.email %></strong> to <strong><%= r.expand?.topic?.name %></strong> again?<% } else { %>Remove <strong><%= r.email %></strong> from the list? Campaigns can mail this address again.<% if (r.reason !== 'manual') { %> It's here because it <%= { unsubscribed: 'unsubscribed', bounced: 'bounced', complained: 'complained' }[r.reason] %>.<% } %><% } %></p>
<form method="post" class="bar"><button class="danger"><%= byTopic ? 'Subscribe again' : 'Remove' %></button> <a class="button" href="<%= listHref(list) %>">Back</a></form>
