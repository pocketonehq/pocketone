<% const { form, rows } = data -%>
<link rel="stylesheet" href="<%= asset('/api-tokens/tokens.css') %>">
<% if (data.token) { -%>
<p><strong>Copy the new token now.</strong> It won't be shown again.</p>
<div class="copy token"><input id="token" class="code" value="<%= data.token %>" readonly aria-label="Token" autocomplete="off"><button type="button" data-copy-from="token">Copy</button></div>
<p>It acts as <strong><%= data.record.ownerEmail || data.record.owner %></strong>. Send it as <code>Authorization: Bearer pbt_…</code>.</p>
<p><a href="/_/api-tokens/">Back to API tokens</a></p>
<% } else { -%>
<%- include('problem') %>
<form method="post" class="settings new-token" data-unsaved>
<label for="name">Name</label>
<input id="name" name="name" value="<%= form.name %>" placeholder="ci" maxlength="200" required>
<label for="days">Expires in days</label>
<input type="number" id="days" name="days" value="<%= form.days %>" min="0" step="any" placeholder="Never">
<label for="ownerCollection">Owner's collection</label>
<select id="ownerCollection" name="ownerCollection">
<% for (const c of data.collections) { %><option value="<%= c %>"<% if (c === form.ownerCollection) { %> selected<% } %>><%= c %></option><% } %>
</select>
<label for="owner">Owner</label>
<input id="owner" name="owner" value="<%= form.owner %>" placeholder="Email or id" autocomplete="off" aria-describedby="owner-help">
<p class="muted help" id="owner-help">The account the token acts as: its email or id. For a superuser's token, empty means you.</p>
<h2>What can it do?</h2>
<label class="check"><input type="checkbox" name="full"<% if (form.full) { %> checked<% } %>> Full rights: everything its owner can do</label>
<div class="scopes">
<p class="muted"><span data-chosen></span>The token can do only what you choose.</p>
<% for (const r of rows) { const level = form.levels[r.name] ?? '', both = r.R && r.W, id = 'level.' + r.name, values = (r.W ?? r.R).values -%>
<div class="scope">
<div class="about"><label for="<%= id %>"><strong><%= r.title %></strong><% if (r.title !== r.name) { %> <code><%= r.name %></code><% } %></label>
<% for (const [s, name] of [[r.R, 'Read only'], [r.W, 'Full access']]) { if (!s) continue -%>
<p class="muted"><%= both ? name + ': ' : '' %><%= s.description %><% if (s.collections?.length) { %> <span class="line">(only accounts in <%= s.collections.join(', ') %>)</span><% } %></p>
<% } -%>
<% if (values) { const only = 'only.' + (r.W ?? r.R).name -%>
<div class="only"><label for="<%= only %>">Only these (<%= values.description || 'values' %>)</label>
<input id="<%= only %>" name="<%= only %>" value="<%= form.only[(r.W ?? r.R).name] %>" placeholder="Every one. Or list some, separated by commas" autocomplete="off"></div>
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
<div class="bar"><button class="primary">Create token</button> <a class="button" href="/_/api-tokens/">Cancel</a></div>
</form>
<script src="<%= asset('/api-tokens/new.js') %>" defer></script>
<% } -%>
