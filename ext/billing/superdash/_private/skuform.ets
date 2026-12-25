<%# The inputs of a SKU's form, in sections: data.fields, data.values, data.errors. %>
<% for (const [legend, keys] of [['Details', ['key', 'name', 'description']], ['What it gives', ['kind', 'grants']], ['In the list', ['active', 'sort']]]) { -%>
<fieldset><legend><%= legend %></legend>
<%- include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors }) %>
</fieldset>
<% } -%>
