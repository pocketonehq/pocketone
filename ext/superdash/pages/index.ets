<% const d = require('./_private/superdash').dashboard(ctx), ui = require('ui') -%>
<% meta('title', 'Dashboard') -%>
<p>You're signed in as <%= d.account %>.</p>
<% if (!d.sidebar.length) { -%>
<%- ui.empty({ title: "There's nothing here for your account yet.", icon: 'inbox' }) %>
<% } -%>
