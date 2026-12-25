<% const { campaignHref } = require('../../_private/mail'), ui = require('ui') -%>
<%- include('campaign') %>
<% if (data.message) { -%>
<p>The message as the first recipient would get it.</p>
<%- include('message', { message: data.message, href: campaignHref(data.c.id, 'message') }) %>
<% } -%>
<%- ui.heading('Send a test') %>
<form method="post">
<%- ui.input({ label: 'Test address', name: 'to', value: data.to, placeholder: data.mine, help: 'Empty sends it to you. Separate several with commas.' }) %>
<%- ui.buttons(ui.button({ label: 'Send test', icon: 'send' })) %>
</form>
