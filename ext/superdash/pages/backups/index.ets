<% const { size, date } = require('api'), { href } = require('./_private/backups'), ui = require('ui') -%>
<% slot('actions', () => { -%>
<% if (!data.running) { %><%- ui.button({ label: 'New backup', icon: 'plus', primary: true, href: '/_/backups/new' }) %><% } %>
<%- ui.button({ label: 'Upload a backup', icon: 'upload', href: '/_/backups/upload' }) %>
<%- ui.button({ label: 'Schedule and storage', icon: 'settings', href: '/_/backups/settings' }) %>
<% }) -%>
<%- include('problem') %>
<% if (data.running) { %><div role="status" data-busy>A backup or restore is running. This page reloads when it's done.</div><% } -%>
<% if (data.rows.length) { -%>
<%- ui.table({
  columns: ['Name', { label: 'Size', numeric: true }, { label: 'Date (UTC)', nowrap: true }, { label: 'Actions', end: true, unseen: true }],
  rows: data.rows.map((b) => [
    ui.mono(b.key), size(b.size), date(b.modified),
    [
      ui.button({ label: 'Download', icon: 'download', small: true, href: href('download', b.key), 'aria-label': 'Download ' + b.key }), ' ',
      ui.button({ label: 'Restore', icon: 'history', small: true, href: href('restore', b.key), 'aria-label': 'Restore ' + b.key }), ' ',
      ui.button({ icon: 'trash-2', small: true, href: href('delete', b.key), title: 'Delete ' + b.key }),
    ],
  ]),
}) %>
<% } else if (!data.problem) { -%>
<%- ui.empty({ title: 'No backups yet.', icon: 'archive' }) %>
<% } -%>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
