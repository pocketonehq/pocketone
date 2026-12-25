<%- include('problem') %>
<p>While the backup is made, the app can be a little slower and some queries can take longer than usual.</p>
<p><strong>If collection files are kept in S3 storage, back them up separately. They aren't in the app's data folder, so they won't be in this backup.</strong></p>
<form method="post" class="settings" data-once="Starting…">
<%- include('inputs', { fields: [{ key: 'name', label: 'Name', type: 'text', placeholder: 'Made for you when left empty', help: 'a-z, 0-9, _ and -, ending with .zip' }], values: { name: data.name }, errors: { name: data.error } }) %>
<div class="bar"><button class="primary">Start backup</button> <a class="button" href="/_/backups/">Cancel</a></div>
</form>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
