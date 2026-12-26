<% const { href } = require('buckets'), ui = require('ui'), { collection: c, collections } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- include('problem') %>
<% if (!collections.length) { %><%- ui.empty({ title: 'The app has no collections to follow.', icon: 'table-2' }) %>
<% } else if (!c) { -%>
<%- ui.lead('Which collection? Each of its records becomes a document, kept in sync as records are saved and deleted.') %>
<ul class="search-choices">
<% for (const x of collections) { %><li><%- ui.link(x.name, '?collection=' + encodeURIComponent(x.name)) %></li>
<% } -%>
</ul>
<% } else { -%>
<p class="lead">Records of <strong><%= c.name %></strong> become documents, kept in sync. <a href="?">Choose another</a></p>
<% if (!data.fields.length) { %><%- ui.empty({ title: 'This collection has no text fields to search.', icon: 'text-search' }) %>
<% } else { -%>
<form method="post" data-unsaved>
<%- ui.radios({ label: "Fields to search. The first one ticked is each record's title.", name: 'field', many: true, value: data.picked,
  options: data.fields.map((f) => ({ value: f.name, label: [f.name, ' ', ui.muted(f.type)] })) }) %>
<%- ui.input({ label: 'Only records matching (optional)', name: 'filter', value: data.filter, placeholder: 'published = true', spellcheck: 'false',
  help: data.followed ? `This bucket already follows ${c.name}. These fields and filter replace the ones it has.` : '' }) %>
<%- ui.buttons(ui.button({ label: `Follow ${c.name}`, primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name), 'data-back': true })) %>
</form>
<% } } -%>
