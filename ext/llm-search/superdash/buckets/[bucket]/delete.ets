<% const { count } = require('api'), { href } = require('buckets'), { b } = data -%>
<p>Delete the bucket <strong><%= b.name %></strong> and everything in it (<%= count(b.sources, 'source') %>, <%= count(b.documents, 'document') %>)? This can't be undone. Apps that search it will find nothing until it's filled again.</p>
<form method="post" class="bar"><button class="danger">Delete bucket</button> <a class="button" href="<%= href(b.name, 'settings') %>">Cancel</a></form>
