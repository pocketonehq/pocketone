<% const ui = require('ui') -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<%- include('skuform') %>
<%- ui.buttons(ui.button({ label: 'Add SKU', primary: true })) %>
</form>
