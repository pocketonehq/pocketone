<% const { count } = require('api'), { href } = require('buckets'), ui = require('ui'), { b } = data -%>
<p>Delete the bucket <strong><%= b.name %></strong> and everything in it (<%= count(b.sources, 'source') %>, <%= count(b.documents, 'document') %>)? This can't be undone. Apps that search it will find nothing until it's filled again.</p>
<%- ui.confirm({ label: 'Delete bucket', icon: 'trash-2', danger: true, cancel: href(b.name, 'settings') }) %>
