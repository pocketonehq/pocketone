<% const { info, values, was } = data.settings, { reporting, errors } = data, { num } = require('api'), ui = require('ui')
const inputs = (...keys) => include('inputs', { fields: keys.map((k) => info.fields.find((f) => f.key === k)), values, errors })
const waits = !reporting.ok && !reporting.exempt && !values.sendWithoutReporting
-%>
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<%- include('problem') %>
<% if (values.allowed) { %><p class="lead">Campaigns go out with the app's <a href="/_/mail/">sender and server</a>, up to <%= num(values.rate) %> messages a second<% if (values.daily) { %> and <%= num(values.daily) %> a day<% } else { %>, with no daily limit<% } %>. Sent today: <%= num(values.sentToday) %>.</p>
<% } -%>
<% if (!values.allowed) { %><%- ui.notice('bad', "Bulk mail isn't available for this app.") %>
<% } else if (waits) { %><%- ui.notice('warn', 'Campaigns wait until bounce reporting works, so addresses that no longer exist stop getting mail.', reporting.setupUrl ? [' ', ui.link('Set it up', reporting.setupUrl)] : '') %><% } -%>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset><legend>Footer</legend>
<%- inputs('postalAddress') %>
<details<% if (errors.footer || (data.problem && !Object.keys(errors).length)) { %> open<% } %>><summary>Edit the footer</summary><%- inputs('footer') %>
<% for (const n of data.notices ?? []) { %><p class="help"><%= n.text %><% if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } %></p>
<% } -%>
</details>
<%- ui.button({ label: 'Preview the footer in a new tab', icon: 'external-link', formaction: '/_/bulkmail/settings/footer', formtarget: '_blank' }) %>
</fieldset>
<fieldset><legend>Bounces and spam reports</legend>
<p class="muted">An address that bounces for good, or reports a campaign as spam, gets no more bulk mail.<% if (reporting.ok) { %> Bounce reporting works. <% if (reporting.setupUrl) { %><a href="<%= reporting.setupUrl %>">See its setup</a><% } %><% } else if (reporting.exempt) { %> In dev mode without an SMTP server, campaigns don't wait for bounce reporting: the mail trap keeps them.<% } %></p>
<%- inputs('unverifyOnBounce', 'complaintUnsubscribesAll', 'sendWithoutReporting') %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
