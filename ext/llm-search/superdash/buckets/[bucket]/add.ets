<% const { href } = require('buckets'), ui = require('ui'), { b } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- include('problem') %>
<form method="post" enctype="multipart/form-data" class="settings" data-add="<%= href(b.name) %>">
<div class="search-drop" data-drop>
<%- ui.file({ label: 'Text files, or zips of them', name: 'file', multiple: true, required: true }) %>
<div data-folders hidden>
<%- ui.file({ label: 'Or a folder', id: 'folder', webkitdirectory: true, help: 'You can also drop files, folders and zips here.' }) %>
</div>
</div>
<p class="help">A file can be 10 MB, a zip 100 MB. Folders and zips leave out binaries, files over 1 MB, dotfiles, node_modules, vendor and lockfiles.</p>
<details<% if (data.ask) { %> open<% } %>><summary>More options</summary>
<%- ui.checkbox({ label: "Without asking, replace what has the same name and add what's already here under another name", name: 'sure', help: data.ask ? 'Choose the files again, and tick this to add them.' : '' }) %>
</details>
<div data-progress aria-live="polite"></div>
<%- ui.buttons(ui.button({ label: 'Add files', icon: 'upload', primary: true }), ui.button({ label: 'Cancel', href: href(b.name), 'data-back': true })) %>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
