<%
const ui = require('ui')
slot('actions', () => { %><%- ui.menu({ title: 'More' }, ui.button({ label: 'Delete index', icon: 'trash-2', danger: true, href: require('../../_private/records').href(data.c, 'indexes', ctx.params.index, 'delete') })) %><% }) -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.saved %>">
<%- ui.textarea({ label: 'SQL', name: 'sql', value: data.sql, code: 'sql', 'data-words': 'sql', rows: 6, required: true }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
