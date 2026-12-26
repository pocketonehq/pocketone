<% const ui = require('ui'); const { form, groups } = data -%>
<link rel="stylesheet" href="<%= asset('/api-tokens/tokens.css') %>">
<% if (data.token) { -%>
<%- ui.notice('warn', ui.html('<strong>Copy the new token now.</strong>'), " It won't be shown again.") %>
<%- ui.code(data.token, { id: 'token' }) %>
<p>It acts as <strong><%= data.record.ownerEmail || data.record.owner %></strong>. Send it with each request, in the header <code>Authorization: Bearer pbt_…</code>.</p>
<%- ui.buttons(ui.button({ label: "I've copied it", icon: 'check', href: '/_/api-tokens/' })) %>
<% } else { -%>
<%- include('problem') %>
<form method="post" class="settings new-token" data-unsaved>
<div class="columns">
<%- ui.input({ label: 'Name', name: 'name', value: form.name, placeholder: 'ci', maxlength: 200, required: true }) %>
<%- ui.input({ label: 'Expires in days', name: 'days', type: 'number', value: form.days, min: 0, step: 'any', placeholder: 'Never' }) %>
</div>
<details<% if (!data.mine || form.owner || data.problem && form.ownerCollection !== '_superusers') { %> open<% } %>><summary><%= data.mine ? 'Make it for another account' : 'The account it acts as' %></summary>
<p class="help">The token acts as this account.<% if (data.mine) { %> Without one it acts as you.<% } %></p>
<div class="columns">
<%- ui.input({ label: 'Account', name: 'owner', value: form.owner, placeholder: 'Email or id', autocomplete: 'off' }) %>
<%- ui.select({ label: 'In the collection', name: 'ownerCollection', value: form.ownerCollection, options: data.collections }) %>
</div>
</details>
<fieldset><legend>What can it do?</legend>
<label class="check"><input type="radio" name="full" value=""<% if (!form.full) { %> checked<% } %>> <span>Only what I choose</span></label>
<label class="check"><input type="radio" name="full" value="on"<% if (form.full) { %> checked<% } %>> <span>Everything its owner can do</span></label>
<div class="scopes">
<% for (const g of groups) { -%>
<section>
<h3><%= g.label %></h3>
<% for (const r of g.rows) { const level = form.levels[r.name] ?? '', both = r.R && r.W, id = 'level.' + r.name, last = r.W ?? r.R -%>
<div class="scope" title="<%= r.name %>">
<div class="about"><label for="<%= id %>"><%= r.title %></label>
<% for (const [s, only] of [[r.R, 'read'], [r.W, 'full']]) { if (!s) continue -%>
<p<% if (both) { %> class="<%= only %>"<% } %>><small><%= s.description %><% if (s.collections?.length) { %> (only accounts in <%= s.collections.join(', ') %>)<% } %></small></p>
<% } -%>
<% if (last.values) { -%>
<div class="only"><%- ui.input({ label: `Only these (${last.values.description || 'values'})`, name: 'only.' + last.name, value: form.only[last.name], placeholder: 'Every one. Or list some, separated by commas', autocomplete: 'off' }) %></div>
<% } -%>
</div>
<select id="<%= id %>" name="<%= id %>">
<option value="">No access</option>
<% for (const [value, s, name] of [['R', r.R, 'Read only'], ['W', r.W, both ? 'Full access' : 'Allow']]) { if (!s) continue -%>
<option value="<%= value %>" data-held="<%= (s.collections ?? []).join(' ') %>"<% if (level === value) { %> selected<% } %>><%= name %></option>
<% } -%>
</select>
</div>
<% } -%>
</section>
<% } -%>
</div>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Create token', icon: 'key-round', primary: true }), ui.html('<span class="muted" data-chosen></span>')) %>
</form>
<script src="<%= asset('/api-tokens/new.js') %>" defer></script>
<% } -%>
