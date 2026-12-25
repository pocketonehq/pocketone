<%
const R = require('../../_private/records')
const value = require('../../_private/value')
const { formFields } = require('../../_private/form')
const { c, rec } = data
const dates = c.fields.filter((f) => f.type === 'autodate')
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p><% } -%>
<p class="muted">id <code><%= rec.id %></code> <button type="button" data-copy="<%= rec.id %>" aria-label="Copy the id">Copy</button><% for (const f of dates) { %> · <%= f.name %> <%- value({ ctx, c, f, rec }) %><% } %></p>
<% if (c.view) { -%>
<div class="scroll"><table><tbody>
<% for (const f of R.columns(c)) { %><tr><th scope="row"><%= f.name %></th><td><%- value({ ctx, c, f, rec, full: true }) %></td></tr><% } %>
</tbody></table></div>
<% } else { -%>
<form method="post" enctype="multipart/form-data" class="settings" data-unsaved data-draft="<%= c.id %>/<%= rec.id %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- include('fields', { c, fields: formFields(c, false), raw: data.raw, errors: data.errors, prints: data.prints, rec }) %>
</fieldset>
<div class="bar"><% if (data.locked) { %><a class="button primary" href="?unlock=1">Unlock</a><% } else { %><button class="primary">Save</button><% } %>
<a class="button" href="<%= R.href(c, 'new') %>?from=<%= encodeURIComponent(rec.id) %>">Duplicate</a>
<a class="button" href="<%= R.href(c, 'delete') %>?id=<%= encodeURIComponent(rec.id) %>">Delete</a></div>
</form>
<% } -%>
<% if (c.auth) { -%>
<h2>Account</h2>
<div class="bar">
<% if (rec.email && !rec.verified) { %><a class="button" href="<%= R.recordHref(c, rec.id) %>/verify">Send verification email</a><% } %>
<% if (rec.email) { %><a class="button" href="<%= R.recordHref(c, rec.id) %>/reset">Send password reset email</a><% } %>
<a class="button" href="<%= R.recordHref(c, rec.id) %>/signout">Sign out everywhere</a>
<a class="button" href="<%= R.recordHref(c, rec.id) %>/token">Make a sign-in token</a>
</div>
<% if (data.linked.length) { -%>
<p>Signs in with <% data.linked.forEach((l, i) => { %><% if (i) { %>, <% } %><a href="<%= R.recordHref({ name: '_externalAuths' }, l.id) %>"><%= l.provider %></a><% }) %>. Delete one there to unlink it.</p>
<% } } -%>
<details><summary>As JSON</summary><button type="button" data-copy-from="json">Copy</button> <a class="button" href="<%= R.href(c, 'download') %>?id=<%= encodeURIComponent(rec.id) %>">Download</a>
<pre id="json" data-code="json"><%= JSON.stringify({ ...rec, expand: undefined }, null, 2) %></pre></details>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/sort.js') %>" defer></script>
<script src="<%= asset('/collections/form.js') %>" defer></script>
<script src="<%= asset('/collections/editor.js') %>" defer></script>
<%- include('code') %>
