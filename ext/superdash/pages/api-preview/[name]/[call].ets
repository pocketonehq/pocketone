<%
const code = require('../_private/sample'), table = require('../_private/table'), ui = require('ui')
const { c, call, current, lang, url } = data
const at = data.languages.indexOf(lang)
const tone = (status) => (status < 300 ? 'ok' : status < 500 ? 'warn' : 'bad')
-%>
<link rel="stylesheet" href="<%= asset('/api-preview/api-preview.css') %>">
<div class="api">
<nav aria-label="Calls">
<% for (const g of data.groups) { -%>
<h3><%= g.heading %></h3>
<ul>
<% for (const x of g.calls) { -%>
<li><% if (x.off) { %><span title="<%= x.off %>"><%= x.label %> (off)</span><% } else { %><a href="<%= data.href(x.slug) %>"<% if (x === current) { %> aria-current="page"<% } %>><%= x.label %></a><% } %></li>
<% } -%>
</ul>
<% } -%>
</nav>
<div>
<h2 class="call"><%= current.label %></h2>
<%- call.about %>

<div class="beside"><h3>Who can call it</h3><a href="/_/collections/<%= c.name %>/rules">Rules</a></div>
<% for (const w of call.who) { -%>
<p><%= w.text %></p>
<% if (w.rule) { %><%- ui.code(w.rule, { lang: 'filter', copy: false }) %><% } -%>
<% } -%>

<div class="beside"><h3>Code</h3>
<%- ui.views('Language', data.languages.map((l) => ({ label: l.label, href: data.href(current.slug, l.slug), current: l === lang }))) %></div>
<%- code({ id: 'code', text: call.code[at], lang: lang.slug, copy: true }) %>
<p><small>It uses the address this dashboard is open at.<% if (lang.docs) { %> <a href="<%= lang.docs %>" target="_blank" rel="noopener noreferrer"><%= lang.label %> SDK docs</a><% } %></small></p>

<% for (const e of call.endpoints) { -%>
<section>
<h3><%= e.title ?? 'Endpoint' %></h3>
<p><%- ui.badge(e.method, 'info') %> <%- ui.copy(e.path, 'Copy the path') %></p>
<% if (e.needs) { %><p>Needs an <code>Authorization: TOKEN</code> header with <%= e.needs %>.</p><% } -%>
<% for (const t of e.params ?? []) { %><%- table(t) %><% } -%>
<%- e.more ?? '' %>
<% if (e.answers) { -%>
<h4>Example responses</h4>
<% e.answers.forEach((a, i) => { -%>
<details<% if (!i) { %> open<% } %>><summary><%- ui.badge(a.status, tone(a.status)) %></summary>
<%- ui.code(a.text, { lang: 'json', copy: false }) %></details>
<% }) -%>
<% } -%>
</section>
<% } -%>
</div>
</div>
<%- include('code') %>
