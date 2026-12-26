<% const { list, r } = data, { listHref } = require('../../../_private/lists'), byTopic = list.name === 'topics' -%>
<%- include('problem') %>
<p><% if (byTopic) { %>Subscribe <strong><%= r.email %></strong> to <strong><%= r.expand?.topic?.name %></strong> again?<% } else { %>Remove <strong><%= r.email %></strong> from the list? Campaigns can mail this address again.<% if (r.reason !== 'manual') { %> It's here because <%= { unsubscribed: 'they unsubscribed', bounced: 'mail to it bounced', complained: 'they reported mail as spam' }[r.reason] %>.<% } %><% } %></p>
<%- require('ui').confirm({ label: byTopic ? 'Subscribe again' : 'Remove', danger: true, cancel: listHref(list), cancelLabel: 'Back' }) %>
