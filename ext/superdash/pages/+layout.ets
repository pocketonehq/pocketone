<%# The page around every page: the sidebar, the bar at the top, and the heading with its tabs. %>
<%
const ui = require('ui')
const d = require('./_private/superdash').dashboard(ctx)
const title = meta('title') || (d.tab?.current === 'page' ? d.tab.label : '')
// A page has one row of tabs. data.tabs that include the area's own tab are ways to look at that tab, and are drawn as
// a small switch below it. Others are the tabs of a thing in the area, and take the place of the area's.
const own = ctx.error ? undefined : data.tabs
const at = (href) => href.split('?')[0].replace(/\/$/, '')
const views = own && d.tab && d.item.tabs.length > 1 && own.some((t) => at(t.href) === at(d.tab.href))
const area = d.item && d.item.tabs.length > 1 && (!own || views)
const onTab = (d.tab?.current === 'page' || views) && !ctx.error
const parents = ctx.error ? [] : [...(own && !area && d.item?.tabs.length > 1 ? [{ label: d.item.label, href: d.item.tabs[0].href }] : []), ...(data.parents || [])]
const flash = ctx.flash()
const actions = ctx.error ? '' : slot('actions')
const head = (level) => ui.header({ title, parents, level }, ...(actions ? [ui.html(actions)] : []))
-%>
<!doctype html>
<html lang="en"<% if (d.scheme) { %> data-scheme="<%= d.scheme %>"<% } %>><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title><%= title ? title + ' - ' : '' %><%= d.appName %></title>
<style nonce="<%= d.nonce %>">:root{--accent:<%= d.accent %>;--on-accent:<%= d.onAccent %>}</style>
<link rel="stylesheet" href="<%= asset('/superdash.css') %>">
<script src="<%= asset('/superdash.js') %>" defer></script>
</head><body>
<% slot('superdash.page', () => { -%>
<a class="skip" href="#main">Skip to the page</a>
<div class="app">
<div class="side">
<a class="brand" href="/_/"><span class="mark" aria-hidden="true"><%= [...d.appName.trim()][0] ?? '' %></span><%= d.appName %></a>
<nav aria-label="Dashboard">
<% for (const s of d.sidebar) { -%>
<h2><%= s.label %></h2>
<ul>
<% for (const i of s.items) { -%>
<li><a href="<%= i.tabs[0].href %>"<% if (i.current) { %> aria-current="<%= i.current %>"<% } %>><%= i.label %></a><%- i.icon %></li>
<% } -%>
</ul>
<% } -%>
</nav>
<% if (d.superuser) { -%>
<footer class="credits">
<a href="https://pocketone.dev/docs" target="_blank" rel="noopener">Docs</a>
<% if (d.pocketone) { %><a href="https://github.com/pocketonehq/pocketone/releases" target="_blank" rel="noopener">PocketOne <%= d.pocketone %></a><% } %>
<a href="https://ganigeorgiev.com/pocketbase/pocketbase/releases" target="_blank" rel="noopener">PocketBase <%= d.pocketbase %></a>
</footer>
<% } -%>
</div>
<div>
<header class="top">
<span class="who"><%- ui.icon('circle-user') %><span><%= d.account %></span> <%- ui.badge(d.accountType) %></span>
<% if (d.superuser && d.stock) { -%>
<form method="post" action="/_/switch"><button class="link" name="to" value="stock">Go back to the old superadmin</button></form>
<% } -%>
<form method="post" action="/_/color-scheme" class="scheme" aria-label="Color scheme">
<% for (const [value, label, icon] of [['light', 'Light', 'sun'], ['dark', 'Dark', 'moon'], ['', 'Auto', 'monitor']]) { -%>
<button name="scheme" value="<%= value %>" aria-pressed="<%= value === d.scheme %>" title="<%= value ? label : 'Auto: follow the computer' %>"><%- ui.icon(icon) %><span class="unseen"><%= label %></span></button>
<% } -%>
</form>
<form method="post" action="/_/logout"><%- ui.button({ label: 'Sign out', icon: 'log-out' }) %></form>
</header>
<main class="page" id="main">
<% if (area) { -%>
<div class="head"><div class="title"><h1><%= d.item.label %></h1><% if (onTab && actions) { %><div class="bar"><%- actions %></div><% } %></div></div>
<%- ui.tabs(d.item.label, d.item.tabs) %>
<% if (title && !onTab) { %><%- head(2) %><% } -%>
<% } else if (title) { -%>
<%- head(1) %>
<% } -%>
<% if (own) { %><%- views ? ui.views(d.tab.label, own) : ui.tabs(title, own) %><% } -%>
<% if (flash) { %><p class="done" role="status"><%= flash %></p><% } -%>
<%- slot() %>
</main></div></div>
<span class="unseen" role="status" data-copied></span>
<% }) -%>
<% const page = slot('superdash.page') -%>
<%- page %>
<%- ui.sprite(page) %>
</body></html>
