<% const ui = require('ui'), { form, errors, known, pick } = data, { other } = require('./form') -%>
<link rel="stylesheet" href="<%= asset('/access/access.css') %>">
<%- include('problem') %>
<form method="post" class="settings permission" data-unsaved>
<% if (data.was) { %><input type="hidden" name="was" value="<%= data.was %>"><% } -%>
<%- ui.select({ label: 'Who', name: 'who', value: form.who, options: [...data.who.map((c) => ({ value: c, label: 'Accounts in ' + c })), { value: '*', label: 'Every signed-in account' }] }) %>
<div class="some"><%- ui.input({ label: 'Only those that match', name: 'where', value: form.where, error: errors.where, placeholder: 'All of them', autocomplete: 'off', spellcheck: 'false', help: ui.html("A filter on the account's own record, such as <code>role = 'support'</code> or <code>verified = true</code>.") }) %></div>
<% if (pick) { -%>
<div class="field"><label for="scope">May use *</label>
<select id="scope" name="scope" required aria-describedby="scope-help<%= errors.scope ? ' scope-error' : '' %>">
<option value="">Choose…</option>
<% for (const s of known) { %><option value="<%= s.name %>" data-about="<%= s.description %>"<% if (form.scope === s.name) { %> selected<% } %>><%= s.title %></option>
<% } -%>
<option value="<%= other %>"<% if (form.scope === other) { %> selected<% } %>>Something else, by its scope…</option>
</select>
<p class="help" id="scope-help"></p>
<% if (errors.scope) { %><p class="wrong" id="scope-error"><%= errors.scope %></p><% } %></div>
<div class="reach"><%- ui.radios({ label: 'Whose data', name: 'reach', value: form.reach, options: [{ value: '', label: "The account's own" }, { value: 'all', label: "Everyone's" }], help: "Something the whole app shares, such as Bulk mail, is reached in full either way." }) %></div>
<% } -%>
<div class="typed"><%- ui.textarea({ label: 'Scopes', name: 'grants', value: form.grants, error: errors.grants, code: true, help: ui.html("One per line. <code>billing</code> is for the account's own data, <code>billing@all</code> for everyone's.") }) %></div>
<%- ui.buttons(ui.button({ label: button, primary: true })) %>
</form>
<% if (known.length) { -%>
<details><summary>What each scope allows</summary>
<%- ui.list(known.map((s) => [[s.title, ui.html('<br>'), ui.mono(s.name)], s.description])) %>
</details>
<% } -%>
<script src="<%= asset('/access/permission.js') %>" defer></script>
