<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.saved %>">
<label for="sql">SQL</label>
<textarea id="sql" name="sql" class="code" data-code="sql" data-words="sql" rows="6" required spellcheck="false">
<%= data.sql %></textarea>
<div class="bar"><button class="primary">Save</button> <a class="button" href="<%= require('../../_private/records').href(data.c, 'indexes', ctx.params.index, 'delete') %>">Delete index</a></div>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
