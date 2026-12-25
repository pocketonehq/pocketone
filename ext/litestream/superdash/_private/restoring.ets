<%# The app restarts to apply a restore. restoring.js opens the main page again when it's back. %>
<p class="done" role="status" data-restoring>Restoring. The app restarts; this page reloads when it's back.</p>
<p><a href="/_/litestream/">Reload</a></p>
<script src="<%= asset('/litestream/restoring.js') %>" defer></script>
