<% const ui = require('ui') -%>
<p>It goes out with the saved settings. Links and codes in it don't work.</p>
<form method="post">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<%- ui.buttons(ui.button({ label: 'Send', icon: 'send', primary: true, 'data-stay': true })) %>
</form>
<script src="<%= asset('/mail/test.js') %>" defer></script>
