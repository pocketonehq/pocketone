<% const { text, merge, review } = data, { count, num } = require('api'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<%- include('problem') %>
<% if (!review) { -%>
<p>Paste the JSON of an <a href="/_/schema/export">export</a>, or choose its file. Nothing changes until you've reviewed it.</p>
<form method="post" enctype="multipart/form-data" data-unsaved>
<%- ui.textarea({ label: 'Collections', name: 'json', value: text, code: 'json', rows: 14, autocomplete: 'off', autocapitalize: 'off' }) %>
<%- ui.file({ label: 'Or a JSON file, which is used instead of the text', name: 'file', accept: '.json,application/json' }) %>
<%- ui.radios({ label: "The app's other collections", name: 'mode', value: merge ? 'merge' : 'replace', options: [
  { value: 'replace', label: "Replace: delete the ones that aren't in the JSON, except system ones" }, { value: 'merge', label: 'Merge: keep them' }],
  help: 'Either way, a collection that is in the JSON ends up with the fields it has there. Its other fields are deleted.' }) %>
<%- ui.buttons(ui.button({ label: 'Review', icon: 'list-checks', primary: true }), text ? ui.button({ label: 'Clear', href: '/_/schema/import' }) : '') %>
</form>
<% } else { const { changes, lost } = review, n = (kind) => changes.filter((c) => c.kind === kind).length -%>
<form method="post" enctype="multipart/form-data">
<textarea name="json" hidden>
<%= text %></textarea>
<input type="hidden" name="mode" value="<%= merge ? 'merge' : 'replace' %>">
<input type="hidden" name="was" value="<%= data.was %>">
<% if (review.otherIds) { -%>
<%- ui.notice('warn', 'Some of these collections or fields have the same name as one in the app but another id. PocketBase goes by the id, so it takes them for new ones.',
  ui.buttons(ui.button({ label: "Use the app's ids", name: 'action', value: 'ids', formnovalidate: true }))) %>
<% } -%>
<% if (!changes.length) { -%>
<%- ui.notice('ok', "The app's collections are already like this. There is nothing to import.") %>
<% } else { -%>
<h2>What changes</h2>
<%- ui.stats(...['Deleted', 'Changed', 'Added'].filter(n).map((kind) => ui.stat(kind, num(n(kind))))) %>
<p><small><%= merge ? "The app's other collections stay." : "Collections that aren't in the JSON are deleted, except system ones." %></small></p>
<% for (const change of changes) { %><%- require('./_private/change')({ change }) %>
<% } -%>
<% if (lost.length) { -%>
<div role="alert"><strong>These are deleted, with their data. This can't be undone.</strong>
<ul>
<% for (const { c, fields, records } of lost) { -%>
<li><% if (fields.length) { %><%= fields.map((f) => `${c.name}.${f.name}`).join(', ') %>, in <%= count(records, 'record') %><% } else if (c.type === 'view') { %><%= c.name %>, a view: the records it shows stay<% } else { %><%= c.name %>, with its <%= count(records, 'record') %> and their files<% } %></li>
<% } -%>
</ul></div>
<%- ui.checkbox({ label: 'Delete them', name: 'lose', required: true }) %>
<% } -%>
<% } -%>
<%- ui.buttons(
  changes.length ? ui.button({ label: 'Import', icon: 'upload', name: 'action', value: 'import', danger: !!lost.length, primary: !lost.length }) : '',
  ui.button({ label: 'Back to the JSON', name: 'action', value: 'edit', formnovalidate: true })) %>
</form>
<% } -%>
<%- include('code') %>
