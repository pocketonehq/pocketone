<%- include('problem') %>
<p>What's in the file isn't checked. Upload only backups from a source you trust.</p>
<form method="post" enctype="multipart/form-data" class="settings" data-once="Uploading…">
<label for="file">Backup, a .zip file</label>
<input type="file" id="file" name="file" accept="application/zip,.zip" required<% if (data.error) { %> aria-invalid="true" aria-describedby="file-error"<% } %>>
<% if (data.error) { %><p class="wrong" id="file-error"><%= data.error %></p><% } -%>
<div class="bar"><button class="primary">Upload</button> <a class="button" href="/_/backups/">Cancel</a></div>
</form>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
