<% const { c, r } = data, { count, date } = require('api'), { every } = require('../../_private/bits'), { campaignHref } = require('../../_private/mail'), ui = require('ui')
const people = count(r.count, 'person', 'people'), at = r.at && date(r.at).slice(0, 16) + ' UTC'
const some = r.count > 0 || r.at || c.repeat_days > 0
-%>
<%- include('problem') %>
<% if (at) { %><p>Send <strong><%= c.name %></strong> at <%= at %>? It reaches <strong><%= people %></strong> as of now. The audience is looked up again when it starts.</p>
<% } else if (r.count) { %><p>Send <strong><%= c.name %></strong> to <strong><%= people %></strong> now?</p>
<% } else if (!data.problem) { %><p><strong><%= c.name %></strong> reaches <strong>0 people</strong> now.</p><% } -%>
<% if (r.mailed || r.suppressed || c.repeat_days) { -%>
<ul>
<% if (r.mailed) { %><li><%= count(r.mailed, 'person', 'people') %> who match had it in the last run, and won't get it again.</li><% } -%>
<% if (r.suppressed) { %><li><%= count(r.suppressed, 'address', 'addresses') %> unsubscribed or suppressed, and won't get it.</li><% } -%>
<% if (c.repeat_days) { %><li><%= every(c.repeat_days) %> it goes to everyone who matches then, <%= c.repeat_until ? `until ${date(c.repeat_until).slice(0, 16)} UTC` : 'until you cancel it' %>.</li><% } -%>
</ul>
<% } -%>
<%- ui.confirm({
  label: some && !data.problem || data.problem?.startsWith('Someone') ? (at ? 'Schedule' : `Send to ${people}`) : undefined,
  icon: at ? 'calendar-clock' : 'send', cancel: campaignHref(c.id), cancelLabel: 'Back', fields: { was: data.was },
}) %>
