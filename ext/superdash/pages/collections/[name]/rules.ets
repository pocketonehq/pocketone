<% const { c, coll, typed, errors } = data, ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<%- include('problem') %>
<% if (data.confirm) { const said = (v) => { if (v.rule) { %><code><%= v.rule %></code><% } else { %><%= v.who %><% } } -%>
<div role="alert">
<p>Change <%= data.changed.length === 1 ? 'this rule' : 'these rules' %>? Nothing is saved yet.</p>
<ul><% for (const r of data.changed) { %><li><strong><%= r.label %></strong><br>Old: <% said(r.from) %><br>New: <% said(r.to) %></li><% } %></ul>
<%- include('confirm', { form: 'edit', value: data.confirm, button: 'Save the rules' }) %>
</div>
<% } -%>
<p>Superusers can always do everything. These rules are for everyone else, through the API.<% if (c.system || coll.system) { %> This is one of PocketBase's own collections, so its rules can't be changed.<% } %></p>
<form method="post" id="edit" data-unsaved data-words="rule" data-collection="<%= c.id %>">
<fieldset<% if (coll.system) { %> disabled<% } %>>
<% for (const r of data.rules) { const t = typed[r.name], id = 'rule.' + r.name, error = errors[r.name] -%>
<fieldset class="rule"<% if (error) { %> aria-describedby="<%= id %>-error"<% } %>><legend><%= r.label %></legend>
<input type="hidden" name="print.<%= r.name %>" value="<%= t.print %>">
<p class="help"><%= r.help %></p>
<div class="choices">
<label class="check"><input type="radio" name="who.<%= r.name %>" value="superusers"<% if (t.who === 'superusers') { %> checked<% } %>> <span><%= r.nobody ?? 'Superusers only' %></span></label>
<% if (r.anyone !== '') { %><label class="check"><input type="radio" name="who.<%= r.name %>" value="anyone"<% if (t.who === 'anyone') { %> checked<% } %>> <span><%= r.anyone ?? 'Anyone, signed in or not' %></span></label><% } %>
<label class="check"><input type="radio" name="who.<%= r.name %>" value="some"<% if (t.who === 'some') { %> checked<% } %>> <span>When this is true:</span></label>
</div>
<textarea id="<%= id %>" name="<%= id %>" class="code" data-code="filter" rows="2" spellcheck="false" aria-label="<%= r.label %> rule"<% if (error) { %> aria-invalid="true"<% } %>>
<%= t.rule %></textarea>
<% if (error) { %><p class="wrong" id="<%= id %>-error"><%= error %></p><% } -%>
</fieldset>
<% } -%>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</fieldset>
</form>
<details><summary>What a rule can use</summary>
<p>A rule is a filter, such as <code>@request.auth.id != "" &amp;&amp; owner = @request.auth.id</code>.</p>
<ul>
<li>This collection's fields: <% c.fields.filter((f) => f.type !== 'password').forEach((f, i) => { %><%= i ? ', ' : '' %><code><%= f.name %></code><% }) %></li>
<li>The signed-in account: <code>@request.auth.*</code></li>
<li>What was sent: <code>@request.body.*</code>, <code>@request.query.*</code>, <code>@request.headers.*</code></li>
<li>Any other collection: <code>@collection.NAME.*</code></li>
<li>The time: <code>@now</code>, <code>@todayStart</code>, <code>@monthStart</code> and others like them</li>
</ul></details>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
<%- include('code') %>
