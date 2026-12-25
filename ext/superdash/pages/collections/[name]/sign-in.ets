<%
const { href } = require('../_private/records')
const { c, values, errors, identity } = data
const wrong = errors[identity]
-%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved data-words="rule" data-collection="<%= c.id %>">
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.password, values, errors }) %>
<fieldset class="group" data-show-if="passwordAuth.enabled"<% if (wrong) { %> aria-describedby="identity-error"<% } %>><legend>Together with one of these</legend>
<% for (const name of data.choices) { -%>
<label class="check"><input type="checkbox" name="<%= identity %>" value="<%= name %>"<% if (values[identity].includes(name)) { %> checked<% } %>> <%= name %></label>
<% } -%>
<p class="muted help">A field that isn't hidden and has a unique index of its own can be here.</p>
<% if (wrong) { %><p class="wrong" id="identity-error"><%= wrong %></p><% } -%>
</fieldset>
<%- include('inputs', { fields: data.fields, values, errors }) %>
<div class="bar"><button class="primary">Save</button></div>
</form>
<% if (data.oauth2) { -%>
<div class="bar"><h2>OAuth2 providers</h2><a class="button" href="<%= href(c, 'sign-in', 'new-provider') %>">Add provider</a></div>
<% if (data.providers.length) { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">Provider</th><th scope="col">Client ID</th></tr></thead>
<tbody>
<% for (const p of data.providers) { -%>
<tr><td><% if (p.logo) { %><img class="provider" src="<%= p.logo %>" alt=""><% } %><a href="<%= href(c, 'sign-in', 'providers', p.name) %>"><%= p.label %></a><% if (p.label !== p.name) { %> <span class="muted"><%= p.name %></span><% } %></td><td><%= p.clientId %></td></tr>
<% } -%>
</tbody></table></div>
<% } else { %><p class="muted"><%= data.coll.oauth2.enabled ? "Signing in with OAuth2 is on, but there's no provider to do it with." : 'No providers.' %></p><% } -%>
<% } -%>
<h2>Emails</h2>
<div class="scroll"><table>
<thead><tr><th scope="col">Email</th><th scope="col">Subject</th></tr></thead>
<tbody>
<% for (const e of data.emails) { -%>
<tr><td><a href="<%= href(c, 'sign-in', 'emails', e.name) %>"><%= e.label %></a></td><td><%= e.subject %></td></tr>
<% } -%>
</tbody></table></div>
<h2>Tokens</h2>
<p><a href="<%= href(c, 'sign-in', 'tokens') %>">How long tokens last</a>, and ending every token there is.</p>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
