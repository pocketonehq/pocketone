<% const { info, values, was } = data.settings, { reporting } = data, { num } = require('api') -%>
<script src="<%= asset('/bulkmail/bulkmail.js') %>" defer></script>
<%- include('problem') %>
<% if (values.allowed) { %><p>Campaigns send through the app's mail server and sender, set on <a href="/_/mail">Sender and server</a>. This app may send <%= num(values.rate) %> messages a second and <%= num(values.daily) %> a day (<%= num(values.sentToday) %> sent today, UTC).</p>
<% } else { %><p class="err">Bulk mail isn't available for this app.</p><% } -%>
<p class="done"><%= reporting.ok ? 'Bounce reporting works.' : reporting.exempt ? "Bounce reporting isn't set up. Dev mode with SMTP off sends to the mail trap, so campaigns don't wait for it." : "Bounce reporting isn't verified, so campaigns wait." %> A permanent bounce always stops bulk mail to the address.
<% if (reporting.summary) { %><%= reporting.summary.replace(/\.?$/, '.') %><% } if (reporting.setupUrl) { %> <a href="<%= reporting.setupUrl %>"><%= reporting.ok ? 'See its setup' : 'Set it up' %></a><% } %></p>
<%- include('notices') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<%- include('inputs', { fields: info.fields, values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button><button formaction="/_/bulkmail/settings/footer" formtarget="_blank">Preview the footer in a new tab</button></div>
</form>
