<% const { href } = require('buckets'), { b } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<%- include('problem') %>
<p class="bar"><a class="button" href="<%= href(b.name, 'add-url') %>">Web page or Git repository</a>
<a class="button" href="<%= href(b.name, 'add-text') %>">Paste text</a>
<a class="button" href="<%= href(b.name, 'add-collection') %>">A collection</a></p>
<h2>Files and folders</h2>
<form method="post" enctype="multipart/form-data" class="settings" data-add="<%= href(b.name) %>">
<div class="drop">
<label for="file">Text files, or zips of them</label>
<input id="file" type="file" name="file" multiple required>
<div data-folders hidden><label for="folder">A folder</label>
<input id="folder" type="file" webkitdirectory>
<p class="muted help">You can also drop files, folders and zips here.</p></div>
</div>
<p class="muted help">A file can be 10 MB, a zip 100 MB. Folders and zips leave out binaries, files over 1 MB, dotfiles, node_modules, vendor and lockfiles.</p>
<label class="check"><input type="checkbox" name="sure"> Without asking, replace what has the same name and add what's already here under another name</label>
<% if (data.ask) { %><p class="muted help">Choose the files again, and tick this to add them.</p><% } -%>
<div data-progress role="status"></div>
<button class="primary">Add</button>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
