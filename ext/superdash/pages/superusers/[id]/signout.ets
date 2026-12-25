<% const { who, me } = data, ui = require('ui') -%>
<%- include('problem') %>
<%- include('signout', { name: who.email, me }) %>
<%- ui.confirm({ label: 'Sign out everywhere' + (me ? ' else' : ''), icon: 'log-out', danger: true, cancel: '/_/superusers/' + who.id }) %>
