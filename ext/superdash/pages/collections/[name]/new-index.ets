<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<fieldset class="group"><legend>Fields, in this order</legend>
<% for (const f of data.coll.fields) { if (f.type === 'password') continue %><label class="check"><input type="checkbox" name="field" value="<%= f.name %>"<% if (data.picked.includes(f.name)) { %> checked<% } %>> <%= f.name %></label>
<% } -%>
</fieldset>
<label class="check"><input type="checkbox" name="unique"<% if (data.unique) { %> checked<% } %>> Unique: no two records can have the same</label>
<details<% if (data.sql) { %> open<% } %>><summary>Write it as SQL</summary>
<label for="sql">SQL, used instead of the above</label>
<textarea id="sql" name="sql" class="code" data-code="sql" data-words="sql" rows="4" spellcheck="false" placeholder="CREATE INDEX `idx_name` ON `<%= data.c.name %>` (`field` DESC) WHERE `field` != ''">
<%= data.sql %></textarea></details>
<button class="primary">Add index</button>
</form>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
