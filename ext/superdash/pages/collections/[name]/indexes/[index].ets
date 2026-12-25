<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.saved %>">
<%- ui.textarea({ label: 'SQL', name: 'sql', value: data.sql, code: 'sql', 'data-words': 'sql', rows: 6, required: true }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Delete index', icon: 'trash-2', href: require('../../_private/records').href(data.c, 'indexes', ctx.params.index, 'delete') })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
