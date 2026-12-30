<% const ui = require('ui') -%>
<%- include('problem') %>
<%- ui.lead("What's in the file isn't checked. Upload only backups from a source you trust.") %>
<form method="post" enctype="multipart/form-data" class="settings" data-upload="/_/backups/upload/parts">
<%- ui.file({ label: 'Backup, a .zip file', name: 'file', accept: 'application/zip,.zip', required: true, error: data.error }) %>
<div data-progress hidden><progress aria-label="Uploaded"></progress> <span></span></div>
<%- ui.buttons(ui.button({ label: 'Upload', primary: true }), ui.button({ label: 'Cancel', href: '/_/backups/', 'data-back': true })) %>
</form>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
