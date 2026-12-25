<% const { formFields } = require('../_private/form') -%>
<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p><% } -%>
<% if (data.from && data.c.fields.some((f) => f.type === 'file')) { %><p class="muted">Files aren't copied.</p><% } -%>
<form method="post" enctype="multipart/form-data" class="settings" data-unsaved>
<%- include('fields', { c: data.c, fields: formFields(data.c, true), raw: data.raw, errors: data.errors }) %>
<button class="primary">Add record</button>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
