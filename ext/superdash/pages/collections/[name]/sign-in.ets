<%
const { href } = require('../_private/records'), ui = require('ui')
const { c, values, errors, identity } = data
slot('actions', () => { -%>
<%- ui.menu({ label: 'Emails', icon: 'mail' }, ...data.emails.map((e) => ui.button({ label: e.label, title: e.subject, href: href(c, 'sign-in', 'emails', e.name), 'data-panel': 'wide' }))) %>
<%- ui.button({ label: 'Tokens', icon: 'key-round', href: href(c, 'sign-in', 'tokens'), 'data-panel': true }) %>
<% }) -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<%- include('problem') %>
<form method="post" class="settings methods" data-unsaved data-words="rule" data-collection="<%= c.id %>">
<input type="hidden" name="was" value="<%= data.was %>">
<% for (const m of data.methods) { const oauth2 = m.key === 'oauth2.enabled' -%>
<section class="method">
<input type="hidden" name="has.<%= m.key %>" value="1">
<%- ui.toggle({ label: ui.html(`<strong>${ui.escape(m.title)}</strong>`), name: m.key, checked: !!values[m.key], help: [m.label, m.help ? ' ' + m.help : ''], error: errors[m.key], 'data-first': oauth2 && !data.providers.length ? 'add-provider' : undefined }) %>
<% if (oauth2) { -%>
<div class="more-of">
<% if (values[m.key] && !data.providers.length) { %><p class="wrong">It's on, but there's no provider to sign in with yet.</p><% } -%>
<% if (data.providers.length) { -%>
<ul class="providers">
<% for (const p of data.providers) { -%>
<li><% if (p.logo) { %><img class="provider" src="<%= p.logo %>" alt=""><% } %><%- ui.link(p.label, href(c, 'sign-in', 'providers', p.name), { 'data-panel': true }) %><% if (p.label !== p.name) { %> <small><%= p.name %></small><% } %><small class="client"><%= p.clientId %></small></li>
<% } -%>
</ul>
<% } -%>
<%- ui.button({ label: 'Add provider', icon: 'plus', small: true, id: 'add-provider', href: href(c, 'sign-in', 'providers') + '/', 'data-panel': true }) %>
</div>
<% } -%>
<% if (m.fields) { -%>
<div class="more-of" data-show-if="<%= m.key %>">
<% if (m.key === 'passwordAuth.enabled') { -%>
<%- ui.radios({ label: 'Together with one of these', name: identity, id: 'identity', many: true, value: values[identity], options: data.choices,
  help: "A field that isn't hidden and has a unique index of its own can be here.", error: errors[identity] }) %>
<% } -%>
<% if (oauth2) { -%>
<details<% if (m.fields.some((f) => errors[f.key])) { %> open<% } %>><summary>What to save about a new account</summary>
<%- include('inputs', { fields: m.fields, values, errors }) %>
</details>
<% } else { %><%- include('inputs', { fields: m.fields, values, errors }) %><% } -%>
</div>
<% } -%>
</section>
<% } -%>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<script src="<%= asset('/collections/sign-in.js') %>" defer></script>
<%- include('code') %>
