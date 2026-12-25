<%
const { href } = require('../_private/records'), ui = require('ui')
const { c, values, errors, identity } = data
-%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved data-words="rule" data-collection="<%= c.id %>">
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.password, values, errors }) %>
<%- ui.radios({ label: 'Together with one of these', name: identity, id: 'identity', many: true, value: values[identity], options: data.choices, 'data-show-if': 'passwordAuth.enabled',
  help: "A field that isn't hidden and has a unique index of its own can be here.", error: errors[identity] }) %>
<%- include('inputs', { fields: data.fields, values, errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<% if (data.oauth2) { -%>
<%- ui.heading('OAuth2 providers', ui.button({ label: 'Add provider', icon: 'plus', href: href(c, 'sign-in', 'new-provider') })) %>
<%- ui.table({
  columns: ['Provider', 'Client ID'],
  rows: data.providers.map((p) => [
    [p.logo ? ui.html(`<img class="provider" src="${p.logo}" alt="">`) : '', ui.link(p.label, href(c, 'sign-in', 'providers', p.name)), p.label !== p.name ? [' ', ui.muted(p.name)] : ''],
    p.clientId,
  ]),
  empty: data.coll.oauth2.enabled ? ui.notice('warn', "Signing in with OAuth2 is on, but there's no provider to do it with.") : 'No providers.',
}) %>
<% } -%>
<h2>Emails</h2>
<%- ui.table({ columns: ['Email', 'Subject'], rows: data.emails.map((e) => [ui.link(e.label, href(c, 'sign-in', 'emails', e.name)), e.subject]) }) %>
<h2>Tokens</h2>
<p><a href="<%= href(c, 'sign-in', 'tokens') %>">How long tokens last</a>, and ending every token there is.</p>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
