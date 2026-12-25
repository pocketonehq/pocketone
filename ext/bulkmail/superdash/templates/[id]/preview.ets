<% const { templateHref } = require('../../_private/mail'), ui = require('ui') -%>
<%- include('template') %>
<form method="post">
<%- ui.input({ label: 'Preview for', name: 'who', value: data.who, placeholder: 'someone@example.com', autocomplete: 'off', help: "An address or a record's id. Empty is a stand-in with no record." }) %>
<%- ui.select({ label: "The record's collection", name: 'collection', value: data.collection, options: data.collections }) %>
<%- ui.buttons(ui.button({ label: 'Preview', icon: 'eye', primary: true }), ui.button({ label: 'Open the message in a new tab', icon: 'external-link', formaction: templateHref(data.t.id, 'message'), formtarget: '_blank' })) %>
<% if (data.message) { %><%- include('message', { message: data.message, href: '' }) %><% } -%>
<%- ui.heading('Send a test') %>
<%- ui.input({ label: 'Test address', name: 'to', value: data.to, placeholder: data.mine, help: 'Empty sends it to you. Separate several with commas.' }) %>
<%- ui.buttons(ui.button({ label: 'Send test', icon: 'send', name: 'action', value: 'test' })) %>
</form>
