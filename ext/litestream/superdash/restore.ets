<%- include('problem') %>
<% if (data.restoring) { -%>
<%- include('restoring') %>
<% } else { -%>
<% if (data.at) { -%>
<p>Restore the database to <strong><%= data.when %></strong>? The app restarts, and changes made after that are replaced: records, collections, settings and accounts. Uploaded files stay as they are.</p>
<% } -%>
<%- require('ui').confirm({ label: data.at ? 'Restore' : undefined, icon: 'history', danger: true, cancel: data.back, cancelLabel: data.at ? 'Cancel' : 'Back' }) %>
<% } -%>
