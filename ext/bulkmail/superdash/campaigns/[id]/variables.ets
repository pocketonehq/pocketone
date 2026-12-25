<%- include('campaign') %>
<p>Values every message can use as <code>{{name}}</code>. An SQL variable is a read-only SELECT, such as <code>SELECT COUNT(*) AS value FROM users</code>. It runs once, when sending starts, and the variable is its first row's <code>value</code> column. To remove a variable, clear its name and value.</p>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<% for (const [i, v] of [...data.rows, { name: '', type: 'text', value: '' }].entries()) { -%>
<div class="group variable" role="group" aria-label="<%= v.name || 'New variable' %>">
<div class="pair"><label>Name <input name="name" value="<%= v.name %>" placeholder="promo" autocomplete="off" spellcheck="false"></label>
<label>Type <select name="type"><% for (const [t, label] of [['text', 'Text'], ['number', 'Number'], ['sql', 'SQL'], ['json', 'JSON']]) { %><option value="<%= t %>"<% if (t === v.type) { %> selected<% } %>><%= label %></option><% } %></select></label></div>
<label>Value <textarea name="value" rows="1" spellcheck="false">
<%= v.value %></textarea></label>
</div>
<% } -%>
<div class="bar"><button class="primary">Save</button><button type="button" data-more=".variable" hidden>Another variable</button></div>
</fieldset>
</form>
