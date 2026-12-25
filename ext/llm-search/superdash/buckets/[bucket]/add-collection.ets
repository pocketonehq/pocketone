<% const { href } = require('buckets'), ui = require('ui'), { collection: c, collections } = data -%>
<p>Each record becomes a document, kept in sync as records are saved and deleted.</p>
<%- include('problem') %>
<% if (!collections.length) { %><%- ui.empty({ title: 'The app has no collections to follow.', icon: 'table-2' }) %>
<% } else { -%>
<form>
<%- ui.select({ label: 'Collection', name: 'collection', required: true, value: c?.name, options: [{ value: '', label: 'Pick one' }, ...collections.map((x) => x.name)] }) %>
<%- ui.buttons(ui.button({ label: 'Choose' })) %>
</form>
<% } -%>
<% if (c && !data.fields.length) { %><%- ui.empty({ title: 'This collection has no text fields to search.', icon: 'text-search' }) %>
<% } else if (c) { -%>
<form method="post" data-unsaved>
<%- ui.radios({ label: "Fields to search. The first one ticked is each record's title.", name: 'field', many: true, value: data.picked,
  options: data.fields.map((f) => ({ value: f.name, label: [f.name, ' ', ui.muted(f.type)] })) }) %>
<%- ui.input({ label: 'Only records matching (optional)', name: 'filter', value: data.filter, placeholder: 'published = true', spellcheck: 'false',
  help: data.followed ? `This bucket already follows ${c.name}. These fields and filter replace the ones it has.` : '' }) %>
<%- ui.buttons(ui.button({ label: `Follow ${c.name}`, primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name, 'add') })) %>
</form>
<% } -%>
