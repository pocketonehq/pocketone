<%# The app restarts to apply a restore. restoring.js opens the main page again when it's back. %>
<div role="status" data-restoring>Restoring. The app restarts; this page reloads when it's back.</div>
<%- require('ui').buttons(require('ui').button({ label: 'Reload', icon: 'refresh-cw', href: '/_/litestream/' })) %>
<script src="<%= asset('/litestream/restoring.js') %>" defer></script>
