<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" data-unsaved>
<%- ui.radios({ label: 'Fields, in this order', name: 'field', many: true, value: data.picked, options: data.coll.fields.filter((f) => f.type !== 'password').map((f) => f.name) }) %>
<%- ui.checkbox({ label: 'Unique: no two records can have the same', name: 'unique', checked: data.unique }) %>
<details<% if (data.sql) { %> open<% } %>><summary>Write it as SQL</summary>
<%- ui.textarea({ label: 'SQL, used instead of the above', name: 'sql', value: data.sql, code: 'sql', 'data-words': 'sql', rows: 4, placeholder: "CREATE INDEX `idx_name` ON `" + data.c.name + "` (`field` DESC) WHERE `field` != ''" }) %>
</details>
<%- ui.buttons(ui.button({ label: 'Add index', primary: true })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
