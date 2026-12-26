<%# The inputs of a SKU's form: data.fields, data.values, data.errors. What few set is behind More options. %>
<% const only = (...keys) => ({ fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors }) -%>
<%- include('inputs', only('name', 'key', 'kind', 'grants', 'active')) %>
<details<% if (data.errors.description || data.errors.sort) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', only('description', 'sort')) %>
</details>
