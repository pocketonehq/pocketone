<% const { href } = require('buckets'), ui = require('ui') -%>
<%- include('problem') %>
<p>The file takes the place of <strong><%= data.s.name %></strong>, under its own name. Unchanged text costs nothing.</p>
<form method="post" enctype="multipart/form-data" class="settings">
<%- ui.file({ label: 'New version', name: 'file', required: true }) %>
<%- ui.buttons(ui.button({ label: 'Replace', icon: 'upload', primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name), 'data-back': true })) %>
</form>
