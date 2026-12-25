<%
const R = require('../../_private/records'), ui = require('ui')
const value = require('../../_private/value')
const { formFields } = require('../../_private/form')
const { c, rec } = data
const dates = c.fields.filter((f) => f.type === 'autodate')
const at = (...path) => R.recordHref(c, rec.id) + '/' + path.join('/')
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<p><small>id</small> <%- ui.copy(rec.id, 'Copy the id') %><% for (const f of dates) { %> <small>· <%= f.name %> <%- value({ ctx, c, f, rec }) %></small><% } %></p>
<% if (c.view) { -%>
<%- ui.icons('code-xml') %>
<%- ui.list(R.columns(c).map((f) => [f.name, value({ ctx, c, f, rec, full: true })])) %>
<% } else { -%>
<form method="post" enctype="multipart/form-data" data-unsaved data-draft="<%= c.id %>/<%= rec.id %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- include('fields', { c, fields: formFields(c, false), raw: data.raw, errors: data.errors, prints: data.prints, rec }) %>
</fieldset>
<%- ui.buttons(
  data.locked ? ui.button({ label: 'Unlock', icon: 'lock-open', primary: true, href: '?unlock=1' }) : ui.button({ label: 'Save', primary: true }),
  ui.button({ label: 'Duplicate', icon: 'copy-plus', href: R.href(c, 'new') + '?from=' + encodeURIComponent(rec.id) }),
  ui.button({ label: 'Delete', icon: 'trash-2', href: R.href(c, 'delete') + '?id=' + encodeURIComponent(rec.id) })) %>
</form>
<% } -%>
<% if (c.auth) { -%>
<h2>Account</h2>
<%- ui.buttons(
  rec.email && !rec.verified ? ui.button({ label: 'Send verification email', icon: 'mail-check', href: at('verify') }) : '',
  rec.email ? ui.button({ label: 'Send password reset email', icon: 'key-round', href: at('reset') }) : '',
  ui.button({ label: 'Sign out everywhere', icon: 'log-out', href: at('signout') }),
  ui.button({ label: 'Make a sign-in token', icon: 'ticket', href: at('token') })) %>
<% if (data.linked.length) { -%>
<p>Signs in with <% data.linked.forEach((l, i) => { %><% if (i) { %>, <% } %><a href="<%= R.recordHref({ name: '_externalAuths' }, l.id) %>"><%= l.provider %></a><% }) %>. Delete one there to unlink it.</p>
<% } } -%>
<details><summary>As JSON</summary>
<%- ui.code(JSON.stringify({ ...rec, expand: undefined }, null, 2), { lang: 'json', id: 'json' }) %>
<%- ui.buttons(ui.button({ label: 'Download', icon: 'download', href: R.href(c, 'download') + '?id=' + encodeURIComponent(rec.id) })) %>
</details>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/sort.js') %>" defer></script>
<script src="<%= asset('/collections/form.js') %>" defer></script>
<script src="<%= asset('/collections/editor.js') %>" defer></script>
<%- include('code') %>
