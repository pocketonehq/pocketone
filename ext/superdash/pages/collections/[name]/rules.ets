<%
const { c, coll, typed, errors } = data, ui = require('ui')
const said = (v) => (v.rule ? ui.mono(v.rule) : ui.escape(v.who))
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<link rel="stylesheet" href="<%= asset('/collections/schema.css') %>">
<%- include('problem') %>
<% if (data.confirm) { -%>
<div role="alert">
<p>Change <%= data.changed.length === 1 ? 'this rule' : 'these rules' %>? Nothing is saved yet.</p>
<ul><% for (const r of data.changed) { %><li><strong><%= r.label %></strong><br>Old: <%- said(r.from) %><br>New: <%- said(r.to) %></li><% } %></ul>
<%- include('confirm', { form: 'edit', value: data.confirm, button: 'Save the rules' }) %>
</div>
<% } -%>
<%- ui.lead('Who can use the records through the API. Superusers can always do everything.', coll.system ? " This is one of PocketBase's own collections, so its rules can't be changed." : '') %>
<form method="post" id="edit" class="rules" data-unsaved data-words="rule" data-collection="<%= c.id %>">
<fieldset<% if (coll.system) { %> disabled<% } %>>
<% for (const r of data.rules) {
  const t = typed[r.name], id = 'rule.' + r.name, error = errors[r.name], nobody = r.nobody ?? 'Superusers only', anyone = r.anyone ?? 'Anyone, signed in or not' -%>
<details class="who"<% if (error) { %> open<% } %>><summary><strong><%= r.label %></strong>
<span class="says superusers"><%- ui.icon('lock') %><%= nobody %></span>
<% if (anyone) { %><span class="says anyone"><%- ui.icon('globe') %><%= anyone %></span><% } -%>
<span class="says some"><%- ui.icon('list-filter') %>When <code data-rule-of="<%= id %>"><%= t.rule %></code></span></summary>
<div class="change" role="group" aria-label="<%= r.label %>"<% if (error) { %> aria-describedby="<%= id %>-error"<% } %>>
<input type="hidden" name="print.<%= r.name %>" value="<%= t.print %>">
<p class="help"><%= r.help %></p>
<div class="choices">
<label class="check"><input type="radio" name="who.<%= r.name %>" value="superusers"<% if (t.who === 'superusers') { %> checked<% } %>> <span><%= nobody %></span></label>
<% if (anyone) { %><label class="check"><input type="radio" name="who.<%= r.name %>" value="anyone"<% if (t.who === 'anyone') { %> checked<% } %>> <span><%= anyone %></span></label><% } -%>
<label class="check"><input type="radio" name="who.<%= r.name %>" value="some"<% if (t.who === 'some') { %> checked<% } %>> <span>When this is true:</span></label>
</div>
<textarea id="<%= id %>" name="<%= id %>" class="code" data-code="filter" rows="2" spellcheck="false" aria-label="<%= r.label %> rule"<% if (error) { %> aria-invalid="true"<% } %>>
<%= t.rule %></textarea>
<% if (error) { %><p class="wrong" id="<%= id %>-error"><%= error %></p><% } -%>
</div>
</details>
<% } -%>
<% if (!coll.system) { %><%- ui.buttons(ui.button({ label: 'Save', primary: true })) %><% } %>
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
<script src="<%= asset('/collections/rules.js') %>" defer></script>
<%- include('code') %>
