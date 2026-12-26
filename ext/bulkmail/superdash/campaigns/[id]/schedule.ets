<% const { fields, values, errors, draft, left, r } = data, { count } = require('api'), { campaignHref } = require('../../_private/mail'), ui = require('ui'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors })
const ready = draft && !left.length
-%>
<%- include('campaign') %>
<% if (ready) { -%>
<div class="left ready"><%- ui.icon('check') %><p>Ready to send to <strong><%= count(r.count, 'person', 'people') %></strong>.<% if (r.suppressed) { %> <%= count(r.suppressed, 'address', 'addresses') %> more <%= r.suppressed === 1 ? 'matches, but is' : 'match, but are' %> <a href="/_/bulkmail/suppressions">suppressed</a>.<% } %></p></div>
<% } else if (draft) { -%>
<section class="left"><h2>Before it can be sent</h2>
<ul>
<% for (const t of left) { %><li><%- ui.icon('circle') %><% if (t.href) { %><a href="<%= t.href %>"><%= t.text %></a><% } else { %><%= t.text %><% } %></li>
<% } -%>
</ul></section>
<% } -%>
<form method="post" data-unsaved class="schedule">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- inputs('scheduled_at', 'repeat_days') %>
<div class="for-repeat"><%- inputs('repeat_until') %></div>
<details<% if (errors.rate_per_sec || values.rate_per_sec) { %> open<% } %>><summary>More options</summary><%- inputs('rate_per_sec') %></details>
<%- ui.buttons(
  ready ? ui.button({ label: 'Review and send', icon: 'send', primary: true, name: 'action', value: 'send', 'data-then': true }) : '',
  ui.button({ label: 'Save', primary: !ready })) %>
</fieldset>
</form>
<a hidden data-panel="small" data-open="send" href="<%= campaignHref(data.c.id, 'send') %>">Send</a>
