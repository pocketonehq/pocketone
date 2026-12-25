<% const { values, errors } = data -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="for" value="<%= values.scope %>">
<%- include('inputs', { fields: data.fields, values, errors }) %>
<details<% if (values.kind || values.model) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', { fields: data.more, values, errors }) %>
</details>
<div class="bar"><button class="primary">Save</button> <a class="button" href="/_/llm/limits">Cancel</a></div>
</form>
