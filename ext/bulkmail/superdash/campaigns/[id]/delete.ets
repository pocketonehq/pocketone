<% const { home } = require('../../_private/campaign'), { c } = data, { count } = require('api'), ui = require('ui') -%>
<%- include('problem') %>
<% if (!data.problem) { %><p>Delete <strong><%= c.name %></strong><% if (data.runs) { %>, its <%= count(data.runs, 'run') %> and the list of the <%= count(data.sends, 'recipient') %> they went to<% } %>? This can't be undone.</p><% } -%>
<%- ui.confirm({ label: data.problem ? undefined : 'Delete campaign', icon: 'trash-2', danger: true, cancel: home(c), cancelLabel: 'Back' }) %>
