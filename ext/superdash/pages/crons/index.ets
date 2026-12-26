<% const ui = require('ui'), br = ui.html('<br>') -%>
<link rel="stylesheet" href="<%= asset('/crons/crons.css') %>">
<%- include('problem') %>
<% if (data.jobs.length) { -%>
<form method="post">
<%- ui.table({
  class: 'jobs',
  columns: ['Job', 'When', 'From', { label: 'Action', end: true, unseen: true }],
  rows: data.jobs.map((j) => [
    j.name === j.id ? j.id : [j.name, br, ui.muted(j.id)],
    [j.schedule, br, ui.muted(j.expression)],
    j.from,
    ui.button({ label: 'Run now', icon: 'play', small: true, name: 'id', value: j.id, 'aria-label': `Run ${j.id} now` }),
  ]),
}) %>
</form>
<% } else { -%>
<%- ui.empty({ title: 'No scheduled jobs.', icon: 'calendar-clock' }) %>
<% } -%>
<%- ui.details('Adding a job', ui.html('<p>Jobs are added in code, with <a href="https://pocketone.dev/docs/reference/javascript/pocketbase#cronadd">JavaScript</a> or Go. Times are in UTC, unless the app\'s code sets another time zone for its jobs.</p>')) %>
