<%- include('problem') %>
<p>The file takes the place of <strong><%= data.s.name %></strong>, under its own name. Unchanged text costs nothing.</p>
<form method="post" enctype="multipart/form-data" class="settings">
<label for="file">New version</label>
<input id="file" type="file" name="file" required>
<button class="primary">Replace</button>
</form>
