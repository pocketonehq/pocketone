<%# What extensions say on this page: data.notices, from settings.ts, or the notices given. They're one box, or with
    quiet: true lines of help, for a place in a form next to what they're about. -%>
<%
const ui = require('ui'), all = locals.notices ?? data.notices ?? []
const rest = (n) => { %><%= n.text %><% if (n.copy) { %> <%- ui.copy(n.copy) %><% } if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } } -%>
<% if (locals.quiet) { for (const n of all) { %><p class="help"><% rest(n) %></p>
<% } } else if (all.length) { %><div role="note"><% for (const n of all) { %><p><strong><%= n.title %></strong>: <% rest(n) %></p><% } %></div>
<% } -%>
