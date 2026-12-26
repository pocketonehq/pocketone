<% const { size } = require('api'), ui = require('ui'), { own, status } = data, last = status.last -%>
<% if (own) { -%>
<% slot('actions', () => { %><%- ui.button({ label: own.running ? 'Compacting…' : 'Compact now', icon: 'shrink', name: 'action', value: 'compact', form: 'compact', disabled: !!own.running }) %><% }) -%>
<%- ui.lead("Deleted records leave free space in the databases' files, and compacting gives it back to the disk. Writes wait while it runs, and it needs free disk space about the size of the database.") %>
<%- ui.stats(...own.databases.map((d) => ui.stat(d.file, size(d.size), d.free ? size(d.free) + ' of it is free' : 'No free space in it'))) %>
<% } -%>
<% if (last?.error) { %><div role="alert">The last run, <%= last.at %>, failed: <%= last.error %></div><% } -%>
<p><% if (!last) { %>Not run yet.<% } else if (!last.error) { %>Last run: <%= last.at %>, <%= size(last.saved) %> given back to the disk.<% if (last.skipped?.length) { %> Skipped (not enough free space to be worth it): <%= last.skipped.join(', ') %>.<% } } %><% if (status.next) { %> Next run: <%= status.next %>.<% } %></p>
<%- include('settings') %>
<% if (own) { %><form method="post" id="compact"></form><% } -%>
