<% const ui = require('ui'); const { form, rows } = data -%>
<link rel="stylesheet" href="<%= asset('/api-tokens/tokens.css') %>">
<% if (data.token) { -%>
<%- ui.notice('warn', ui.html('<strong>Copy the new token now.</strong>'), " It won't be shown again.") %>
<%- ui.code(data.token, { id: 'token' }) %>
<p>It acts as <strong><%= data.record.ownerEmail || data.record.owner %></strong>. Send it as <code>Authorization: Bearer pbt_…</code>.</p>
<%- ui.buttons(ui.button({ label: 'Back to API tokens', icon: 'arrow-left', href: '/_/api-tokens/' })) %>
<% } else { -%>
<%- include('problem') %>
<form method="post" class="settings new-token" data-unsaved>
<fieldset><legend>Token</legend>
<%- ui.input({ label: 'Name', name: 'name', value: form.name, placeholder: 'ci', maxlength: 200, required: true }) %>
<%- ui.input({ label: 'Expires in days', name: 'days', type: 'number', value: form.days, min: 0, step: 'any', placeholder: 'Never' }) %>
</fieldset>
<fieldset><legend>Owner</legend>
<%- ui.select({ label: "Owner's collection", name: 'ownerCollection', value: form.ownerCollection, options: data.collections }) %>
<%- ui.input({ label: 'Owner', name: 'owner', value: form.owner, placeholder: 'Email or id', autocomplete: 'off', help: "The account the token acts as: its email or id. For a superuser's token, empty means you." }) %>
</fieldset>
<fieldset><legend>What can it do?</legend>
<%- ui.toggle({ label: 'Full rights: everything its owner can do', name: 'full', checked: form.full }) %>
<div class="scopes">
<p><small><span data-chosen></span>The token can do only what you choose.</small></p>
<% for (const r of rows) { const level = form.levels[r.name] ?? '', both = r.R && r.W, id = 'level.' + r.name, values = (r.W ?? r.R).values -%>
<div class="scope">
<div class="about"><label for="<%= id %>"><strong><%= r.title %></strong><% if (r.title !== r.name) { %> <code><%= r.name %></code><% } %></label>
<% for (const [s, name] of [[r.R, 'Read only'], [r.W, 'Full access']]) { if (!s) continue -%>
<p><small><%= both ? name + ': ' : '' %><%= s.description %><% if (s.collections?.length) { %> (only accounts in <%= s.collections.join(', ') %>)<% } %></small></p>
<% } -%>
<% if (values) { const only = 'only.' + (r.W ?? r.R).name -%>
<div class="only"><%- ui.input({ label: `Only these (${values.description || 'values'})`, name: only, value: form.only[(r.W ?? r.R).name], placeholder: 'Every one. Or list some, separated by commas', autocomplete: 'off' }) %></div>
<% } -%>
</div>
<select id="<%= id %>" name="<%= id %>" aria-label="Access to <%= r.title %>">
<option value="">No access</option>
<% for (const [value, s, name] of [['R', r.R, 'Read only'], ['W', r.W, both ? 'Full access' : 'Allow']]) { if (!s) continue -%>
<option value="<%= value %>" data-held="<%= (s.collections ?? []).join(' ') %>"<% if (level === value) { %> selected<% } %>><%= name %></option>
<% } -%>
</select>
</div>
<% } -%>
</div>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Create token', icon: 'key-round', primary: true }), ui.button({ label: 'Cancel', href: '/_/api-tokens/' })) %>
</form>
<script src="<%= asset('/api-tokens/new.js') %>" defer></script>
<% } -%>
