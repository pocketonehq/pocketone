<% const { c, r } = data, { count, date } = require('api'), { every } = require('../../_private/bits'), { campaignHref } = require('../../_private/mail')
const people = count(r.count, 'person', 'people'), at = r.at && date(r.at).slice(0, 16) + ' UTC'
const some = r.count > 0 || r.at || c.repeat_days > 0
-%>
<%- include('problem') %>
<% if (at) { %><p>Send <strong><%= c.name %></strong> at <%= at %>? It reaches <strong><%= people %></strong> as of now. The audience is looked up again when it starts.</p>
<% } else if (r.count) { %><p>Send <strong><%= c.name %></strong> to <strong><%= people %></strong> now?</p>
<% } else if (!data.problem) { %><p><strong><%= c.name %></strong> reaches <strong>0 people</strong> now.</p><% } -%>
<ul>
<% if (r.mailed) { %><li><%= count(r.mailed, 'person', 'people') %> who match had it in the last run, and won't get it again.</li><% } -%>
<% if (r.suppressed) { %><li><%= count(r.suppressed, 'address', 'addresses') %> unsubscribed or suppressed, and won't get it.</li><% } -%>
<% if (c.repeat_days) { %><li><%= every(c.repeat_days) %> it goes to everyone who matches then, <%= c.repeat_until ? `until ${date(c.repeat_until).slice(0, 16)} UTC` : 'until you cancel it' %>.</li><% } -%>
</ul>
<form method="post" class="bar"><input type="hidden" name="was" value="<%= data.was %>">
<% if (some && !data.problem || data.problem?.startsWith('Someone')) { %><button class="primary"><%= at ? 'Schedule' : `Send to ${people}` %></button><% } %>
<a class="button" href="<%= campaignHref(c.id) %>">Back</a></form>
