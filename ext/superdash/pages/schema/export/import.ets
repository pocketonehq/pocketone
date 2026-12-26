<% const { text, merge, review } = data, { count, num } = require('api'), ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<ol class="steps"><li<% if (!review) { %> aria-current="step"<% } %>>Choose the collections</li><li<% if (review) { %> aria-current="step"<% } %>>Review and import</li></ol>
<%- include('problem') %>
<% if (!review) { -%>
<form method="post" enctype="multipart/form-data" data-unsaved>
<%- ui.file({ label: 'The JSON file of an export', name: 'file', accept: '.json,application/json' }) %>
<%- ui.textarea({ label: 'Or its text', name: 'json', value: text, code: 'json', rows: 6, autocomplete: 'off', autocapitalize: 'off', help: 'A chosen file is used instead of the text.' }) %>
<%- ui.radios({ label: "The app's other collections", name: 'mode', value: merge ? 'merge' : 'replace', options: [
  { value: 'replace', label: "Replace: delete the ones that aren't in the JSON, except system ones" }, { value: 'merge', label: 'Merge: keep them' }],
  help: 'Either way, a collection that is in the JSON ends up with the fields it has there. Its other fields are deleted.' }) %>
<%- ui.buttons(ui.button({ label: 'Review', icon: 'list-checks', primary: true }), text ? ui.button({ label: 'Clear', href: '/_/schema/export/import' }) : '', ui.muted("Nothing changes yet.")) %>
</form>
<% } else { const { changes, lost } = review, n = (kind) => changes.filter((c) => c.kind === kind).length -%>
<form method="post" enctype="multipart/form-data" class="settings review">
<textarea name="json" hidden>
<%= text %></textarea>
<input type="hidden" name="mode" value="<%= merge ? 'merge' : 'replace' %>">
<input type="hidden" name="was" value="<%= data.was %>">
<% if (review.otherIds) { -%>
<%- ui.notice('warn', 'Some of these collections or fields have the same name as one in the app but another id. PocketBase goes by the id, so it takes them for new ones.',
  ui.buttons(ui.button({ label: "Use the app's ids", name: 'action', value: 'ids', formnovalidate: true }))) %>
<% } -%>
<% if (!changes.length) { -%>
<p>The app's collections are already like this. There is nothing to import.</p>
<% } else { -%>
<p><strong><%= [['Deleted', 'deleted'], ['Changed', 'changed'], ['Added', 'added']].filter(([k]) => n(k)).map(([k, word], i) => `${i ? num(n(k)) : count(n(k), 'collection')} ${word}`).join(', ') %>.</strong>
<%= merge ? "The app's other collections stay." : "Collections that aren't in the JSON are deleted, except system ones." %></p>
<% for (const change of changes) { %><%- require('../_private/change')({ change }) %>
<% } -%>
<% if (lost.length) { -%>
<div role="alert"><strong>These are deleted, with their data. This can't be undone.</strong>
<ul>
<% for (const { c, fields, records } of lost) { -%>
<li><% if (fields.length) { %><%= fields.map((f) => `${c.name}.${f.name}`).join(', ') %>, in <%= count(records, 'record') %><% } else if (c.type === 'view') { %><%= c.name %>, a view: the records it shows stay<% } else { %><%= c.name %>, with its <%= count(records, 'record') %> and their files<% } %></li>
<% } -%>
</ul>
<%- ui.checkbox({ label: 'Delete them', name: 'lose', required: true }) %></div>
<% } -%>
<% } -%>
<%- ui.buttons(
  changes.length ? ui.button({ label: 'Import', icon: 'upload', name: 'action', value: 'import', danger: !!lost.length, primary: !lost.length }) : '',
  ui.button({ label: 'Back to the JSON', name: 'action', value: 'edit', formnovalidate: true })) %>
</form>
<% } -%>
<%- include('code') %>
