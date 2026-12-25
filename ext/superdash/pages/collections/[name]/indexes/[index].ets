<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.saved %>">
<label for="sql">SQL</label>
<textarea id="sql" name="sql" class="code" data-words="sql" rows="6" required spellcheck="false">
<%= data.sql %></textarea>
<div class="bar"><button class="primary">Save</button> <button name="action" value="delete">Delete index</button></div>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
