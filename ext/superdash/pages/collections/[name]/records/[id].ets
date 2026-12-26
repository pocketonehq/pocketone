<%
const R = require('../../_private/records'), ui = require('ui')
const value = require('../../_private/value')
const { formFields } = require('../../_private/form')
const { c, rec, at, errors } = data
const dates = c.fields.filter((f) => f.type === 'autodate')
// an account's password is seldom changed here, so it's out of the way
const fields = c.view ? [] : formFields(c, false), password = fields.filter((f) => c.auth && f.name === 'password'), rest = fields.filter((f) => !password.includes(f))
const download = R.href(c, 'download') + '?id=' + encodeURIComponent(rec.id)
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (!c.view) slot('actions', () => { -%>
<%- ui.menu({ title: 'More' },
  ui.button({ label: 'Duplicate', icon: 'copy-plus', href: at('/duplicate') }),
  ui.button({ label: 'Download as JSON', icon: 'download', href: download, download: true }),
  !c.auth ? '' : [
    rec.email && !rec.verified ? ui.button({ label: 'Send verification email', icon: 'mail-check', href: at('/verify') }) : '',
    rec.email ? ui.button({ label: 'Send password reset email', icon: 'key-round', href: at('/reset') }) : '',
    ui.button({ label: 'Make a sign-in token', icon: 'ticket', href: at('/token') }),
    ui.button({ label: 'Sign out everywhere', icon: 'log-out', href: at('/signout') })],
  ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: at('/delete') })) %>
<% }) -%>
<p class="about"><%- ui.copy(rec.id, 'Copy the id') %><% for (const f of dates) { %><span><%= f.name %> <%- value({ ctx, c, f, rec }) %></span><% } %></p>
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<% if (c.view) { -%>
<%- ui.icons('code-xml') %>
<%- ui.list(R.columns(c).filter((f) => f.name !== 'id' && f.type !== 'autodate').map((f) => [f.name, value({ ctx, c, f, rec, full: true })])) %>
<% } else { -%>
<form class="record" method="post" action="<%= data.self %>" enctype="multipart/form-data" data-unsaved data-draft="<%= c.id %>/<%= rec.id %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- include('fields', { c, fields: rest, raw: data.raw, errors, prints: data.prints, rec }) %>
<% if (password.length) { -%>
<details class="more"<% if (errors.password) { %> open<% } %>><summary>Change the password</summary>
<%- include('fields', { c, fields: password, raw: data.raw, errors, prints: data.prints, rec }) %>
</details>
<% } -%>
</fieldset>
<%- ui.buttons(data.locked ? ui.button({ label: 'Unlock', icon: 'lock-open', primary: true, href: at('', { unlock: '1' }) }) : ui.button({ label: 'Save', primary: true, title: 'Ctrl+S or Cmd+S saves and stays here' })) %>
</form>
<% } -%>
<% if (data.linked.length) { -%>
<p>Signs in with <% data.linked.forEach((l, i) => { %><% if (i) { %>, <% } %><a href="<%= R.recordHref({ name: '_externalAuths' }, l.id) %>"><%= l.provider %></a><% }) %>. Delete one there to unlink it.</p>
<% } -%>
<details><summary>As JSON</summary>
<%- ui.code(JSON.stringify({ ...rec, expand: undefined }, null, 2), { lang: 'json', id: 'json' }) %>
<% if (c.view) { %><%- ui.buttons(ui.button({ label: 'Download', icon: 'download', href: download, download: true })) %><% } -%>
</details>
<%- include('scripts') %>
