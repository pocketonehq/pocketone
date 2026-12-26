<% const { templateHref } = require('../../_private/mail'), ui = require('ui'), { who, collection, message } = data
const about = who ? `?who=${encodeURIComponent(who)}&collection=${encodeURIComponent(collection)}` : ''
-%>
<link rel="stylesheet" href="<%= asset('/bulkmail/bulkmail.css') %>">
<%- include('problem') %>
<form method="post">
<% if (message) { %><%- include('message', { message, href: templateHref(data.t.id, 'message') + about, note: who ? '' : 'For a stand-in, without a record.' }) %><% } -%>
<details<% if (who) { %> open<% } %>><summary>Preview it for someone</summary>
<div class="inline">
<%- ui.input({ label: "Address or record id", name: 'who', value: who, placeholder: 'someone@example.com', autocomplete: 'off' }) %>
<%- ui.select({ label: "The record's collection", name: 'collection', value: collection, options: data.collections }) %>
<%- ui.button({ label: 'Preview', icon: 'eye' }) %>
</div></details>
<%- include('test', { to: data.to, mine: data.mine }) %>
</form>
