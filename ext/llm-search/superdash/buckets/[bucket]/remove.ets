<% const { count } = require('api'), { href } = require('buckets'), ui = require('ui'), { b, s } = data -%>
<p>Take <strong><%= s.name %></strong> out of the bucket, with its <%= count(s.documents, 'document') %>? <%= s.kind === 'collection' ? "The collection's own records stay." : 'To have it back, add it again.' %></p>
<%- ui.confirm({ label: 'Remove', icon: 'trash-2', danger: true, cancel: href(b.name) }) %>
