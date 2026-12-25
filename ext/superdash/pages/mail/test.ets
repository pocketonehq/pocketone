<p>It goes out with the saved settings. Links and codes in it don't work.</p>
<form method="post" class="settings">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- include('result') %>
<div class="bar"><button class="primary" data-stay>Send</button></div>
</form>
<script src="<%= asset('/mail/test.js') %>" defer></script>
