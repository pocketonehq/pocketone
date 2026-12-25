<%
const code = require('../_private/code'), table = require('../_private/table')
const { c, call, current, lang, url } = data
const at = data.languages.indexOf(lang)
-%>
<link rel="stylesheet" href="<%= asset('/api-preview/api-preview.css') %>">
<div class="api">
<nav aria-label="Calls">
<% for (const g of data.groups) { -%>
<h2><%= g.heading %></h2>
<ul>
<% for (const x of g.calls) { -%>
<li><% if (x.off) { %><span class="muted" title="<%= x.off %>"><%= x.label %> (off)</span><% } else { %><a href="<%= data.href(x.slug) %>"<% if (x === current) { %> aria-current="page"<% } %>><%= x.label %></a><% } %></li>
<% } -%>
</ul>
<% } -%>
</nav>
<div>
<%- call.about %>

<h2>Who can call it</h2>
<% for (const w of call.who) { -%>
<p><%= w.text %></p>
<% if (w.rule) { %><pre><%= w.rule %></pre><% } -%>
<% } -%>
<p><a href="/_/collections/<%= c.name %>/rules">Rules of <%= c.name %></a></p>

<h2>Code</h2>
<nav class="tabs" aria-label="Language"><ul>
<% for (const l of data.languages) { -%>
<li><a href="<%= data.href(current.slug, l.slug) %>"<% if (l === lang) { %> aria-current="page"<% } %>><%= l.label %></a></li>
<% } -%>
</ul></nav>
<%- code({ id: 'code', text: call.code[at], lang: lang.slug, copy: true }) %>
<p class="muted help">It uses the app's address, <%= url %>, from the <a href="/_/application/">application settings</a>.<% if (lang.docs) { %> <a href="<%= lang.docs %>" target="_blank" rel="noopener noreferrer"><%= lang.label %> SDK docs</a><% } %></p>

<% for (const e of call.endpoints) { -%>
<section>
<h2><%= e.title ?? 'Endpoint' %></h2>
<p class="endpoint"><strong><%= e.method %></strong> <code><%= e.path %></code></p>
<% if (e.needs) { %><p>Needs an <code>Authorization: TOKEN</code> header with <%= e.needs %>.</p><% } -%>
<% for (const t of e.params ?? []) { %><%- table(t) %><% } -%>
<%- e.more ?? '' %>
<% if (e.answers) { -%>
<h3>Example responses</h3>
<% e.answers.forEach((a, i) => { -%>
<details<% if (!i) { %> open<% } %>><summary><%= a.status %></summary>
<%- code({ text: a.text }) %></details>
<% }) -%>
<% } -%>
</section>
<% } -%>
</div>
</div>
