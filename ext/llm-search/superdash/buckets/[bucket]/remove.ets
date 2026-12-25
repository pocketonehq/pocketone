<% const { count } = require('api'), { href } = require('buckets'), { b, s } = data -%>
<p>Take <strong><%= s.name %></strong> out of the bucket, with its <%= count(s.documents, 'document') %>? <%= s.kind === 'collection' ? "The collection's own records stay." : 'To have it back, add it again.' %></p>
<form method="post" class="bar"><button class="danger">Remove</button> <a class="button" href="<%= href(b.name) %>">Cancel</a></form>
