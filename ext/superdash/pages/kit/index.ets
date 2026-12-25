<%
// Every part of the kit, drawn by the code beside it. Superusers open it by its address; it's in no menu.
const ui = require('ui'), { groups } = require('./_private/examples')
meta('title', 'Components')
const run = (e) => [new Function('ui', 'return ' + e.code)(ui)].flat(9).join('\n')
-%>
<link rel="stylesheet" href="<%= asset('/kit/kit.css') %>">
<p>What the dashboard's pages are made of. A page gets them with <code>const ui = require('ui')</code> and writes <code>&lt;%- ui.button({ label: 'Save' }) %&gt;</code>. Text given to a function is escaped. <a href="/_/kit/icons">Search the icons</a>.</p>
<nav class="kit-nav" aria-label="Sections"><% for (const g of groups) { %><a href="#<%= g.title.toLowerCase().replace(/\W+/g, '-') %>"><%= g.title %></a><% } %></nav>
<% for (const g of groups) { -%>
<h2 id="<%= g.title.toLowerCase().replace(/\W+/g, '-') %>"><%= g.title %></h2>
<% if (g.about) { %><p><%= g.about %></p><% } -%>
<% for (const e of g.examples) { -%>
<section class="kit<% if (e.wide) { %> wide<% } %>">
<div class="kit-about"><h3><%= e.name %></h3><p><%= e.about %></p></div>
<div class="kit-demo"><%- e.code ? run(e) : include('example', { name: e.name }) %></div>
<%- ui.code(e.code ?? e.html) %>
</section>
<% } } -%>
<%- include('code') %>
