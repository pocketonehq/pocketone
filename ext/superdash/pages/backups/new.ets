<% const ui = require('ui') -%>
<%- include('problem') %>
<%- ui.lead("A copy of all of the app's data, in one file. The app can be a little slower while it's made.") %>
<% if (data.filesElsewhere) { -%>
<%- ui.notice('warn', "This app's uploaded files are in S3 storage. Back them up separately: they won't be in this backup.") %>
<% } -%>
<form method="post" class="settings" data-once="Starting…">
<%- ui.input({ label: 'Name', name: 'name', value: data.name, placeholder: 'Made for you when left empty', help: 'a-z, 0-9, _ and -, ending with .zip', error: data.error, autocomplete: 'off', spellcheck: 'false' }) %>
<%- ui.buttons(ui.button({ label: 'Start backup', primary: true }), ui.button({ label: 'Cancel', href: '/_/backups/', 'data-back': true })) %>
</form>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
