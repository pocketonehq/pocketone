<% const { collection: c, collections } = data -%>
<p class="muted">Each record becomes a document, kept in sync as records are saved and deleted.</p>
<%- include('problem') %>
<% if (!collections.length) { %><p class="muted">The app has no collections to follow.</p>
<% } else { -%>
<form class="settings"><label for="collection">Collection</label>
<div class="pair"><select id="collection" name="collection" required><option value="">Pick one</option>
<% for (const x of collections) { %><option value="<%= x.name %>"<% if (x === c) { %> selected<% } %>><%= x.name %></option><% } %>
</select><button>Choose</button></div></form>
<% } -%>
<% if (c && !data.fields.length) { %><p class="muted">This collection has no text fields to search.</p>
<% } else if (c) { -%>
<form method="post" class="settings" data-unsaved>
<fieldset class="group"><legend>Fields to search. The first one ticked is each record's title.</legend>
<% for (const f of data.fields) { -%>
<label class="check"><input type="checkbox" name="field" value="<%= f.name %>"<% if (data.picked.includes(f.name)) { %> checked<% } %>> <%= f.name %> <span class="muted"><%= f.type %></span></label>
<% } -%>
</fieldset>
<label for="filter">Only records matching (optional)</label>
<input id="filter" name="filter" class="code" value="<%= data.filter %>" placeholder="published = true" spellcheck="false">
<% if (data.followed) { %><p class="muted help">This bucket already follows <%= c.name %>. These fields and filter replace the ones it has.</p><% } -%>
<button class="primary">Follow <%= c.name %></button>
</form>
<% } -%>
