<%# The page around every page: the sidebar, and the heading with its tabs. %>
<%
const ui = require('ui')
const d = require('./_private/superdash').dashboard(ctx)
const item = ctx.error ? undefined : d.item, settings = item?.groups
const title = meta('title') || (d.tab?.current === 'page' ? d.tab.label : '')
// A page has one row of tabs, and only the pages that are a tab have it: one further down has a way back instead.
// data.tabs that include the area's own tab are ways to look at that tab, and are drawn as a small switch below it.
// Others are the tabs of a thing in the area. Settings has a list on the left where another area has tabs.
const own = ctx.error ? undefined : data.tabs
const at = (href) => href.split('?')[0].replace(/\/$/, '')
const views = own && d.tab && (settings || item.tabs.length > 1) && own.some((t) => at(t.href) === at(d.tab.href))
const onTab = item && (d.tab?.current === 'page' || views)
const area = onTab && !settings && item.tabs.length > 1
const above = data.parents ?? (onTab || !d.tab ? [] : [{ label: d.tab.label, href: d.tab.href }])
const parents = ctx.error || onTab ? [] : [...(item && !settings && item.tabs.length > 1 && above[0]?.label !== item.label ? [{ label: item.label, href: item.tabs[0].href }] : []), ...above]
const flash = ctx.flash()
const actions = ctx.error ? '' : slot('actions')
-%>
<!doctype html>
<html lang="en"<% if (d.scheme) { %> data-scheme="<%= d.scheme %>"<% } %>><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title><%= title ? title + ' - ' : '' %><%= d.appName %></title>
<style nonce="<%= d.nonce %>">:root{--accent:<%= d.accent %>;--on-accent:<%= d.onAccent %>}</style>
<link rel="stylesheet" href="<%= asset('/superdash.css') %>">
<script src="<%= asset('/framed.js') %>"></script>
<script src="<%= asset('/superdash.js') %>" defer></script>
<script src="<%= asset('/panel.js') %>" defer></script>
</head><body>
<% slot('superdash.page', () => { -%>
<a class="skip" href="#main">Skip to the page</a>
<div class="app">
<div class="phone"><button type="button" class="icon-only" popovertarget="side" aria-label="Menu"><%- ui.icon('menu') %></button><a href="/_/"><%= d.appName %></a></div>
<div class="side" id="side" popover>
<a class="brand" href="/_/"><span class="mark" aria-hidden="true"><%= [...d.appName.trim()][0] ?? '' %></span><%= d.appName %></a>
<button type="button" class="find" data-finder hidden><%- ui.icon('search') %>Go to…<kbd></kbd></button>
<nav aria-label="Dashboard">
<ul>
<li><a href="/_/"<% if (ctx.req.url.pathname === '/_/' && !ctx.error) { %> aria-current="page"<% } %>>Home</a><%- ui.icon('house') %></li>
</ul>
<% for (const s of d.sidebar) { -%>
<% if (s.label) { %><h2><%= s.label %></h2><% } %>
<ul<% if (!s.label) { %> class="last"<% } %>>
<% for (const i of s.items) { -%>
<li><a href="<%= i.tabs[0].href %>"<% if (i.current) { %> aria-current="<%= i.current %>"<% } %>><%= i.label %></a><%- i.icon %></li>
<% } -%>
</ul>
<% } -%>
</nav>
<details class="menu account"><summary><%- ui.icon('circle-user') %><span><strong><%= d.account %></strong><small><%= d.superuser ? 'Superuser' : d.accountType %></small></span><%- ui.icon('chevrons-up-down') %></summary><div>
<form method="post" action="/_/color-scheme" class="scheme" aria-label="Color scheme">
<% for (const [value, label, icon] of [['light', 'Light', 'sun'], ['dark', 'Dark', 'moon'], ['', 'Auto', 'monitor']]) { -%>
<button name="scheme" value="<%= value %>" aria-pressed="<%= value === d.scheme %>" title="<%= value ? label : 'Auto: follow the computer' %>"><%- ui.icon(icon) %><span class="unseen"><%= label %></span></button>
<% } -%>
</form>
<% if (d.superuser && d.stock) { -%>
<form method="post" action="/_/switch"><%- ui.button({ label: 'Go back to the old superadmin', icon: 'undo-2', name: 'to', value: 'stock' }) %></form>
<% } -%>
<form method="post" action="/_/logout"><%- ui.button({ label: 'Sign out', icon: 'log-out' }) %></form>
</div></details>
<% if (d.superuser) { -%>
<footer class="credits">
<a href="https://pocketone.dev/docs" target="_blank" rel="noopener"><%- ui.icon('book-open') %>Docs</a>
<a href="https://github.com/pocketonehq/pocketone/releases" target="_blank" rel="noopener"><%- ui.icon('git-pull-request-arrow') %>PocketOne <%= d.version %></a>
</footer>
<% } -%>
</div>
<div class="sheet<%= settings ? ' settled' : '' %>">
<% if (settings) { -%>
<nav class="groups" aria-label="Settings">
<% for (const g of settings) { -%>
<h2><%= g.label %></h2>
<ul>
<% for (const t of g.tabs) { %><li><a href="<%= t.href %>"<% if (t.current) { %> aria-current="<%= t.current %>"<% } %>><%= t.label %></a></li>
<% } -%>
</ul>
<% } -%>
</nav>
<% } -%>
<main class="page" id="main">
<% if (area) { -%>
<%- ui.header({ title: item.label }, ...(actions ? [ui.html(actions)] : [])) %>
<div class="tabrow"><%- ui.tabs(item.label, item.tabs) %><% if (item.settings) { %><a class="setup" href="<%= item.settings %>"><%- ui.icon('settings') %>Settings</a><% } %></div>
<% } else if (title) { -%>
<%- ui.header({ title, parents }, ...(actions ? [ui.html(actions)] : [])) %>
<% } -%>
<% if (own) { %><%- views ? ui.views(d.tab.label, own) : ui.tabs(title, own) %><% } -%>
<%- slot() %>
</main></div></div>
<% if (flash) { %><p class="toast" role="status"><%- ui.icon('check') %><span><%= flash %></span></p><% } -%>
<span class="unseen" role="status" data-copied></span>
<dialog class="finder" aria-label="Go to"<% if (d.superuser) { %> data-collections="/_/collections/all-names"<% } %>>
<input type="search" placeholder="Go to…" aria-label="Go to" autocomplete="off">
<ul>
<% for (const i of d.sidebar.flatMap((s) => s.items)) for (const g of i.groups ?? [{ tabs: i.tabs }]) for (const t of g.tabs) { -%>
<li><a href="<%= t.href %>"><%- i.icon %><span><%= t.label %></span><small><%= i.groups ? i.label + ' / ' + g.label : i.label === t.label ? '' : i.label %></small></a></li>
<% } -%>
</ul>
<p hidden>Nothing has that name.</p>
</dialog>
<%- ui.icons('table-2', 'x', 'maximize-2') %>
<% }) -%>
<% const page = slot('superdash.page') -%>
<%- page %>
<%- ui.sprite(page) %>
</body></html>
