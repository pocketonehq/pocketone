<% const { size, date } = require('api'), ui = require('ui'), b = data.backup -%>
<%- include('problem') %>
<% if (data.started) { -%>
<div role="status" data-busy>Restoring <strong><%= b.key %></strong>. The app restarts when it's done, and this page then opens the list of backups. You may have to sign in again, with an account from the backup.</div>
<p>If the restore fails, the data stays as it was and the reason is in <a href="/_/logs/">Logs</a>.</p>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
<% } else { -%>
<p>Restore <strong><%= b.key %></strong> (<%= size(b.size) %>, <%= date(b.modified) %> UTC)?</p>
<div role="note" class="warn">
<p><strong>Restore only backups you trust.</strong></p>
<p>All of the app's data, including its settings, users and superusers, is replaced with what's in the backup. The app then restarts.</p>
<p>Restoring works only on UNIX-based systems, such as Linux and macOS.</p>
</div>
<p>What happens:</p>
<ol>
<li>The content of the backup replaces the current <code>pb_data</code>.</li>
<li>The app restarts.</li>
<li>Migrations that the restored <code>pb_data</code> lacks are applied.</li>
<li>The app starts serving as usual.</li>
</ol>
<p>If the backup isn't valid, for example because <code>data.db</code> is missing, the current data is put back.</p>
<form method="post">
<%- ui.field({ label: ['Type ', ui.html('<strong>'), b.key, ui.html('</strong>'), ' to go on'], id: 'confirm' },
  ui.input({ name: 'confirm', value: data.typed, required: true, autocomplete: 'off', spellcheck: 'false' })) %>
<%- ui.buttons(
  ui.button({ label: 'Restore backup', icon: 'history', danger: true }),
  ui.button({ label: 'Copy name', icon: 'copy', type: 'button', 'data-copy': b.key }),
  ui.button({ label: 'Cancel', href: '/_/backups/' })) %>
</form>
<% } -%>
