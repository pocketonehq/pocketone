<%# Asks before a rename: data.rename, from asking in schema.ts. The page's form has the id edit. -%>
<% if (data.rename) { const { what, from, to, left, confirm } = data.rename -%>
<div class="err" role="alert">
<p>Rename the <%= what %> <strong><%= from %></strong> to <strong><%= to %></strong>? Nothing is saved yet. Apps and code that use the old name have to be changed by hand.</p>
<% if (left.length) { %><p>Check these too. They still mention <%= from %> after the change:</p>
<ul><% for (const l of left) { %><li><%= l %></li><% } %></ul><% } -%>
<%- include('confirm', { form: 'edit', value: confirm, button: 'Save and rename' }) %>
</div>
<% } -%>
