<% const { values, errors } = data, ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/llm/style.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="for" value="<%= values.scope %>">
<%- include('inputs', { fields: data.fields.filter((f) => f.key === 'scope'), values, errors }) %>
<div class="llm-row">
<%- include('inputs', { fields: data.fields.filter((f) => f.key !== 'scope'), values, errors }) %>
</div>
<p class="help">Tokens and calls are whole numbers. 0 refuses every call the limit counts.</p>
<details<% if (values.kind || values.model) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', { fields: data.more, values, errors }) %>
</details>
<%- ui.buttons(ui.button({ label: ctx.params.id ? 'Save' : 'Add limit', primary: true }), ui.button({ label: 'Cancel', href: '/_/llm/limits', 'data-back': true })) %>
</form>
