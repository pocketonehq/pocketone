<% const { formFields } = require('../_private/form'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<% if (data.from && data.c.fields.some((f) => f.type === 'file')) { %><%- ui.notice('info', "Files aren't copied.") %><% } -%>
<form method="post" enctype="multipart/form-data" data-unsaved<% if (!data.from) { %> data-draft="<%= data.c.id %>/"<% } %>>
<%- include('fields', { c: data.c, fields: formFields(data.c, true), raw: data.raw, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Add record', primary: true })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/sort.js') %>" defer></script>
<script src="<%= asset('/collections/form.js') %>" defer></script>
<script src="<%= asset('/collections/editor.js') %>" defer></script>
<%- include('code') %>
