<% const ui = require('ui') -%>
<%- include('problem') %>
<p>While the backup is made, the app can be a little slower and some queries can take longer than usual.</p>
<%- ui.notice('warn', "If collection files are kept in S3 storage, back them up separately. They aren't in the app's data folder, so they won't be in this backup.") %>
<form method="post" data-once="Starting…">
<%- ui.input({ label: 'Name', name: 'name', value: data.name, placeholder: 'Made for you when left empty', help: 'a-z, 0-9, _ and -, ending with .zip', error: data.error, autocomplete: 'off', spellcheck: 'false' }) %>
<%- ui.buttons(ui.button({ label: 'Start backup', primary: true }), ui.button({ label: 'Cancel', href: '/_/backups/' })) %>
</form>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
