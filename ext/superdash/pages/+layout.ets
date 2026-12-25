<%# The page around every page: the header, the sidebar, and the heading with its tabs. %>
<%
const d = require('./_private/superdash').dashboard(ctx)
const title = meta('title') || (d.tab?.current === 'page' ? d.tab.label : '')
const parents = ctx.error ? [] : data.parents || []
const onTab = d.tab?.current === 'page' && !ctx.error
const flash = ctx.flash()
-%>
<!doctype html>
<html lang="en"<% if (d.scheme) { %> data-scheme="<%= d.scheme %>"<% } %>><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title><%= title ? title + ' - ' : '' %><%= d.appName %></title>
<style nonce="<%= d.nonce %>">:root{--accent:<%= d.accent %>}</style>
<link rel="stylesheet" href="<%= asset('/superdash.css') %>">
<script src="<%= asset('/superdash.js') %>" defer></script>
</head><body>
<header>
<strong><a href="/_/"><%= d.appName %></a></strong>
<span class="muted"><%= d.account %> (<%= d.accountType %>)</span>
<% if (d.superuser && d.stock) { -%>
<form method="post" action="/_/switch"><input type="hidden" name="to" value="stock"><button class="link">Go back to the old superadmin</button></form>
<% } -%>
<form method="post" action="/_/color-scheme" class="scheme" aria-label="Color scheme">
<% for (const [value, label] of [['light', 'Light'], ['dark', 'Dark'], ['', 'Auto']]) { -%>
<button name="scheme" value="<%= value %>" aria-pressed="<%= value === d.scheme %>"<% if (!value) { %> title="Follow the computer"<% } %>><%= label %></button>
<% } -%>
</form>
<form method="post" action="/_/logout"><button>Sign out</button></form>
</header>
<div class="shell">
<% if (d.sidebar.length) { -%>
<nav aria-label="Dashboard">
<% for (const s of d.sidebar) { -%>
<h2><%= s.label %></h2>
<ul>
<% for (const i of s.items) { -%>
<li><a href="<%= i.tabs[0].href %>"<% if (i.current) { %> aria-current="<%= i.current %>"<% } %>><%= i.label %></a></li>
<% } -%>
</ul>
<% } -%>
</nav>
<% } -%>
<main class="page">
<% const crumbs = () => { %><% for (const p of parents) { %><a href="<%= p.href %>"><%= p.label %></a> <span class="muted">&gt;</span> <% } %><%= title %><% } -%>
<% if (d.item && d.item.tabs.length > 1) { -%>
<h1><%= d.item.label %></h1>
<nav class="tabs" aria-label="<%= d.item.label %>"><ul>
<% for (const t of d.item.tabs) { -%>
<li><a href="<%= t.href %>"<% if (t.current) { %> aria-current="<%= t.current %>"<% } %>><%= t.label %></a></li>
<% } -%>
</ul></nav>
<% if (title && !onTab) { %><h2><% crumbs() %></h2><% } -%>
<% } else if (title) { -%>
<h1><% crumbs() %></h1>
<% } -%>
<% if (data.tabs && !ctx.error) { -%>
<nav class="tabs" aria-label="<%= title %>"><ul>
<% for (const t of data.tabs) { -%>
<li><a href="<%= t.href %>"<% if (t.current) { %> aria-current="page"<% } %>><%= t.label %></a></li>
<% } -%>
</ul></nav>
<% } -%>
<% if (flash) { %><p class="done" role="status"><%= flash %></p><% } -%>
<%- slot() %>
</main></div>
<% if (d.superuser) { -%>
<footer class="credits muted">
<a href="https://pocketone.dev/docs" target="_blank" rel="noopener">Docs</a>
<% if (d.pocketone) { %><a href="https://github.com/pocketonehq/pocketone/releases" target="_blank" rel="noopener">PocketOne <%= d.pocketone %></a><% } %>
<a href="https://ganigeorgiev.com/pocketbase/pocketbase/releases" target="_blank" rel="noopener">PocketBase <%= d.pocketbase %></a>
</footer>
<% } -%>
</body></html>
