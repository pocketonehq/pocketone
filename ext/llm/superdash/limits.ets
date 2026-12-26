<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/llm/style.css') %>">
<%- ui.lead('Who can use the AI models, and how much.') %>
<div class="llm-who">
<% for (const g of data.groups) { -%>
<section>
<header><div><h2><%= g.title %></h2><p><%= g.says %></p></div>
<%- ui.button({ label: g.off ? 'Allow guests' : 'Add limit', icon: 'plus', small: true, href: g.add, 'data-panel': true, 'aria-label': g.off ? undefined : 'Add limit: ' + g.title }) %></header>
<% if (g.lines.length) { %><ul>
<% for (const l of g.lines) { -%>
<li><div><%- ui.link(l.words, '/_/llm/limits/edit/' + l.id, { 'data-panel': true }) %><% if (l.said) { %><small><%= l.said %></small><% } %></div>
<% if (l.full) { %><%- ui.badge(l.share === undefined ? 'Off' : 'Used up', 'bad') %><% } else if (l.share !== undefined) { %><progress value="<%= l.share %>" aria-hidden="true"></progress><% } %>
<%- ui.menu({ title: 'More for ' + l.words }, ui.button({ label: 'Remove', icon: 'trash-2', danger: true, href: '/_/llm/limits/remove/' + l.id, 'data-panel': 'small' })) %></li>
<% } -%>
</ul><% } %>
</section>
<% } -%>
</div>
<%- ui.details('How calls are counted', ui.html(`<p>Page code says whom a call is for with <code>$llm.for(ctx)</code>. Plain <code>$llm</code> counts only toward the whole app.</p>
<p>Limits are checked before a call and counted after it, so the last one can go over by its own cost.</p>
<p>The app's own code can cap guests' calls itself. Those go through without a limit here.</p>`)) %>
