<% const { text, merge, review } = data, { count, num } = require('api') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<%- include('problem') %>
<% if (!review) { -%>
<p>Paste the JSON of an <a href="/_/schema/export">export</a>, or choose its file. Nothing changes until you've reviewed it.</p>
<form method="post" enctype="multipart/form-data" class="settings" data-unsaved>
<label for="json">Collections</label>
<textarea id="json" name="json" class="code" data-code="json" rows="14" spellcheck="false" autocomplete="off" autocapitalize="off">
<%= text %></textarea>
<label for="file">Or a JSON file, which is used instead of the text</label>
<input type="file" id="file" name="file" accept=".json,application/json">
<fieldset class="group"><legend>The app's other collections</legend>
<label class="check"><input type="radio" name="mode" value="replace"<% if (!merge) { %> checked<% } %>> Replace: delete the ones that aren't in the JSON, except system ones</label>
<label class="check"><input type="radio" name="mode" value="merge"<% if (merge) { %> checked<% } %>> Merge: keep them</label>
<p class="muted help">Either way, a collection that is in the JSON ends up with the fields it has there. Its other fields are deleted.</p>
</fieldset>
<div class="bar"><button class="primary">Review</button><% if (text) { %> <a class="button" href="/_/schema/import">Clear</a><% } %></div>
</form>
<% } else { const { changes, lost } = review -%>
<form method="post" enctype="multipart/form-data">
<textarea name="json" hidden>
<%= text %></textarea>
<input type="hidden" name="mode" value="<%= merge ? 'merge' : 'replace' %>">
<input type="hidden" name="was" value="<%= data.was %>">
<% if (review.otherIds) { -%>
<div class="group"><p>Some of these collections or fields have the same name as one in the app but another id. PocketBase goes by the id, so it takes them for new ones.</p>
<button name="action" value="ids" formnovalidate>Use the app's ids</button></div>
<% } -%>
<% if (!changes.length) { -%>
<p class="done" role="status">The app's collections are already like this. There is nothing to import.</p>
<% } else { -%>
<h2>What changes</h2>
<p class="muted"><%= ['Deleted', 'Changed', 'Added'].map((kind) => [kind, changes.filter((c) => c.kind === kind).length]).filter(([, n]) => n).map(([kind, n]) => `${kind}: ${num(n)}`).join(', ') %>. <%= merge ? "The app's other collections stay." : "Collections that aren't in the JSON are deleted, except system ones." %></p>
<% for (const change of changes) { %><%- require('./_private/change')({ change }) %>
<% } -%>
<% if (lost.length) { -%>
<div class="err"><strong>These are deleted, with their data. This can't be undone.</strong>
<ul>
<% for (const { c, fields, records } of lost) { -%>
<li><% if (fields.length) { %><%= fields.map((f) => `${c.name}.${f.name}`).join(', ') %>, in <%= count(records, 'record') %><% } else if (c.type === 'view') { %><%= c.name %>, a view: the records it shows stay<% } else { %><%= c.name %>, with its <%= count(records, 'record') %> and their files<% } %></li>
<% } -%>
</ul></div>
<label class="check"><input type="checkbox" name="lose" required> Delete them</label>
<% } -%>
<% } -%>
<div class="bar"><% if (changes.length) { %><button name="action" value="import" class="<%= lost.length ? 'danger' : 'primary' %>">Import</button> <% } %><button name="action" value="edit" formnovalidate>Back to the JSON</button></div>
</form>
<% } -%>
<%- include('code') %>
