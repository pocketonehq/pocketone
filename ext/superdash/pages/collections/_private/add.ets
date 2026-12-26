<%
const { c, errors, raw } = data, ui = require('ui')
// PocketBase makes the id up, so it's out of the way
const fields = require('./form').formFields(c, true), id = fields.filter((f) => f.name === 'id'), rest = fields.filter((f) => f.name !== 'id')
if (c.auth) rest.sort((a, b) => (b.name === 'email') - (a.name === 'email')) // before the password
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<form class="record" method="post" action="<%= data.self %>" enctype="multipart/form-data" data-unsaved<% if (!data.copies) { %> data-draft="<%= c.id %>/"<% } %>>
<% if (data.copies && c.fields.some((f) => f.type === 'file')) { %><p class="help">Files aren't copied.</p><% } -%>
<%- include('fields', { c, fields: rest, raw, errors }) %>
<details class="more"<% if (errors.id) { %> open<% } %>><summary>Choose the id yourself</summary>
<%- include('fields', { c, fields: id, raw, errors }) %>
</details>
<%- ui.buttons(ui.button({ label: 'Add record', primary: true })) %>
</form>
<%- include('scripts') %>
