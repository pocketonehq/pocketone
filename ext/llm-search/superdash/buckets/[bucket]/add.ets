<% const { href } = require('buckets'), ui = require('ui'), { b } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- include('problem') %>
<%- ui.buttons(
  ui.button({ label: 'Web page or Git repository', icon: 'globe', href: href(b.name, 'add-url') }),
  ui.button({ label: 'Paste text', icon: 'clipboard-paste', href: href(b.name, 'add-text') }),
  ui.button({ label: 'A collection', icon: 'table-2', href: href(b.name, 'add-collection') })) %>
<form method="post" enctype="multipart/form-data" data-add="<%= href(b.name) %>">
<fieldset class="drop"><legend>Files and folders</legend>
<%- ui.file({ label: 'Text files, or zips of them', name: 'file', multiple: true, required: true,
  help: 'A file can be 10 MB, a zip 100 MB. Folders and zips leave out binaries, files over 1 MB, dotfiles, node_modules, vendor and lockfiles.' }) %>
<div data-folders hidden>
<%- ui.file({ label: 'A folder', id: 'folder', webkitdirectory: true, help: 'You can also drop files, folders and zips here.' }) %>
</div>
</fieldset>
<%- ui.checkbox({ label: "Without asking, replace what has the same name and add what's already here under another name", name: 'sure', help: data.ask ? 'Choose the files again, and tick this to add them.' : '' }) %>
<div data-progress aria-live="polite"></div>
<%- ui.buttons(ui.button({ label: 'Add', icon: 'upload', primary: true })) %>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
