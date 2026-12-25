<% const ui = require('ui') -%>
<%- include('problem') %>
<% if (data.groups.length) { -%>
<form method="post">
<% for (const g of data.groups) { -%>
<h2><%= g.label %></h2>
<%- ui.table({
  columns: ['Id', 'Schedule', { label: 'Action', end: true, unseen: true }],
  rows: g.jobs.map((j) => [
    ui.mono(j.id), ui.mono(j.expression),
    ui.button({ label: 'Run now', icon: 'play', small: true, name: 'id', value: j.id, 'aria-label': `Run ${j.id} now` }),
  ]),
}) %>
<% } -%>
</form>
<% } else { -%>
<%- ui.empty({ title: 'No scheduled jobs.', icon: 'calendar-clock' }) %>
<% } -%>
<p><small>Jobs are added in code, with <a href="https://pocketone.dev/docs/reference/javascript/pocketbase#cronadd">JavaScript</a> or Go.</small></p>
