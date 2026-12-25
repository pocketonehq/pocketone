<% const ui = require('ui') -%>
<p>Who can use the models, and how much.</p>
<% for (const g of data.groups) { -%>
<%- ui.heading(g.title + (g.off ? ': off' : ''), ui.button({ label: g.off ? 'Allow guests' : 'Add limit', icon: 'plus', href: g.add, 'aria-label': g.off ? undefined : 'Add limit: ' + g.title })) %>
<% if (g.off) { %><p>Guest calls are refused until you set a limit for all guests together, unless the app's own code caps them.</p><% } -%>
<% if (g.some) { %><p>The limits for all guests together count only some kinds or models. Other guest calls are refused, unless the app's own code caps them.</p><% } -%>
<% if (g.none) { %><p><small><%= g.none %></small></p><% } -%>
<% if (g.lines.length) { -%>
<%- ui.table({
  columns: ['Limit', 'Used', { label: 'Remove', end: true, unseen: true }],
  rows: g.lines.map((l) => [
    ui.link(l.words, '/_/llm/limits/edit/' + l.id),
    [l.said ? (l.full ? ui.badge(l.said, 'bad') : ui.muted(l.said)) : '', l.share !== undefined ? ui.html(`<br><progress value="${l.share}" aria-hidden="true"></progress>`) : ''],
    ui.button({ icon: 'trash-2', small: true, href: '/_/llm/limits/remove/' + l.id, title: 'Remove ' + l.words }),
  ]),
}) %>
<% } } -%>
<p><small>Page code says whom a call is for with <code>$llm.for(ctx)</code>. Plain <code>$llm</code> counts only toward the whole app. Limits are checked before a call and counted after it, so the last one can go over by its own cost.</small></p>
