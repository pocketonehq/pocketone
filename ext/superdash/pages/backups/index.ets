<%
const { size, date } = require('api'), { automatic, href } = require('./_private/backups'), ui = require('ui')
const { rows, schedule: s } = data, setup = '/_/backups/settings'
const add = ui.button({ label: 'New backup', icon: 'plus', primary: true, href: '/_/backups/new', 'data-panel': true })
-%>
<% slot('actions', () => { -%>
<% if (rows.length && !data.running) { %><%- add %><% } %>
<%- ui.menu({ title: 'More' },
  ui.button({ label: 'Upload a backup', icon: 'upload', href: '/_/backups/upload', 'data-panel': true }),
  ui.button({ label: 'Schedule and storage', icon: 'settings', href: setup, 'data-panel': true })) %>
<% }) -%>
<%- include('problem') %>
<% if (data.running) { %><div role="status" data-busy>A backup or restore is running. This page reloads when it's done.</div><% } -%>
<% if (s.on) { -%>
<%- ui.lead(s.next ? `Next automatic backup: ${s.next} UTC` : 'The next automatic backup is never due', s.words ? ` (${s.words[0].toLowerCase()}${s.words.slice(1)}). ` : '. ',
  s.last ? `The last one was made on ${s.last}. ` : data.problem ? '' : 'None are kept yet. ', ui.link('Change', setup, { 'data-panel': true })) %>
<% } else { -%>
<%- ui.lead('Automatic backups are off. ', ui.link('Set a schedule', setup, { 'data-panel': true })) %>
<% } -%>
<% if (rows.length) { -%>
<%- ui.table({
  columns: ['Backup', { label: 'Size', numeric: true }, { label: 'Made (UTC)', nowrap: true }, { label: 'Actions', end: true, unseen: true }],
  rows: rows.map((b) => [
    [b.key, automatic(b) ? [' ', ui.badge('Automatic')] : ''], size(b.size), date(b.modified),
    ui.menu({ title: 'Actions for ' + b.key },
      ui.button({ label: 'Download', icon: 'download', href: href('download', b.key) }),
      ui.button({ label: 'Restore', icon: 'history', href: href('restore', b.key) }),
      ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: href('delete', b.key), 'data-panel': 'small' })),
  ]),
}) %>
<% } else if (!data.problem && !data.running) { -%>
<%- ui.empty({ title: 'No backups yet.', text: "A backup is a copy of all of the app's data, in one file.", icon: 'archive' }, add) %>
<% } -%>
<script src="<%= asset('/backups/backups.js') %>" defer></script>
