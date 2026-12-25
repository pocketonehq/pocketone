<% const { values, errors } = data, ui = require('ui') -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="for" value="<%= values.scope %>">
<%- include('inputs', { fields: data.fields, values, errors }) %>
<details<% if (values.kind || values.model) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', { fields: data.more, values, errors }) %>
</details>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: '/_/llm/limits' })) %>
</form>
