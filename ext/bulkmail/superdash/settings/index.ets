<% const { info, values, was } = data.settings, { reporting } = data, { num } = require('api'), ui = require('ui')
const footer = ['postalAddress', 'footer'], inputs = (fields) => include('inputs', { fields, values, errors: data.errors })
-%>
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<%- include('problem') %>
<% if (values.allowed) { %><p>Campaigns send through the app's mail server and sender, set on <a href="/_/mail">Sender and server</a>. This app may send <%= num(values.rate) %> messages a second and <%= num(values.daily) %> a day (<%= num(values.sentToday) %> sent today, UTC).</p>
<% } else { %><%- ui.notice('bad', "Bulk mail isn't available for this app.") %><% } -%>
<%- ui.notice(reporting.ok ? 'ok' : reporting.exempt ? 'info' : 'warn',
  reporting.ok ? 'Bounce reporting works.' : reporting.exempt ? "Bounce reporting isn't set up. Dev mode with SMTP off sends to the mail trap, so campaigns don't wait for it." : "Bounce reporting isn't verified, so campaigns wait.",
  ' A permanent bounce always stops bulk mail to the address.',
  reporting.summary ? ' ' + reporting.summary.replace(/\.?$/, '.') : '',
  reporting.setupUrl ? [' ', ui.link(reporting.ok ? 'See its setup' : 'Set it up', reporting.setupUrl)] : '') %>
<%- include('notices') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset><legend>Footer</legend>
<%- inputs(info.fields.filter((f) => footer.includes(f.key))) %>
<%- ui.buttons(ui.button({ label: 'Preview the footer in a new tab', icon: 'external-link', formaction: '/_/bulkmail/settings/footer', formtarget: '_blank' })) %>
</fieldset>
<fieldset><legend>Bounces and complaints</legend>
<%- inputs(info.fields.filter((f) => !footer.includes(f.key))) %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
