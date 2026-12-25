<%
const { num, date } = require('api'), { kindLabel, money } = require('./_private/llm'), { dateText, dollars, used } = require('./_private/usage')
const person = require('./_private/person'), ui = require('ui')
const { totals, by, names } = data
-%>
<p>What your app's calls used and cost. Days, months and times are in UTC.</p>
<%- ui.form({ class: 'bar toolbar' }, ...data.choices.map((c) => ui.select({ label: c.label, name: c.name, value: c.value, options: c.options })), ui.button({ label: 'Show' })) %>
<%- ui.stats(ui.stat('Spent', money(dollars(totals))), ui.stat('Calls', num(totals.calls)), ui.stat('Refused', num(totals.refused))) %>
<% if (data.empty) { -%>
<p>No calls in this period.<% if (!data.providers) { %> <a href="/_/llm/providers">Add a provider</a> to call its models.<% } %></p>
<% } else { -%>
<% if (data.chart) { %><h2><%= data.chart.title %></h2>
<% if (data.chart.none) { %><p><small><%= data.chart.none %></small></p><% } else { %><%- ui.chart(data.chart) %><% } } -%>
<h2>Where it goes</h2>
<%- ui.table({
  columns: [by.label, ...['Spent', 'Calls', 'Used', 'Refused'].map((label) => ({ label, numeric: true }))],
  rows: data.rows.map((r) => [
    by.value === 'model' ? ui.mono(r.key) : by.value === 'subject' ? person({ subject: r.key, names }) : by.value === 'kind' ? kindLabel(r.key) : dateText(r.key),
    money(dollars(r)), num(r.calls), used(r), r.refused ? num(r.refused) : '–',
  ]),
}) %>
<% if (data.rows.length === data.top) { %><p><small>Only the first <%= data.top %> are listed.</small></p><% } -%>
<h2>Latest calls</h2>
<%- ui.table({
  columns: [{ label: 'When (UTC)', nowrap: true }, 'Model', 'Person', { label: 'Used', numeric: true }, { label: 'Cost', numeric: true }],
  rows: data.calls.map((c) => [
    ui.link(date(c.created), '/_/llm/calls/' + c.id),
    [ui.mono(c.model), ' ', ui.badge(kindLabel(c.kind)), c.refused ? [ui.html('<br>'), ui.badge(c.refused, 'bad')] : ''],
    person({ subject: c.subject, names }),
    c.refused ? '–' : used(c),
    c.refused ? ui.badge('Refused', 'bad') : c.estimated ? ui.html(`<span title="Worked out from the model's listed price">≈ ${ui.escape(money(dollars(c)))}</span>`) : money(dollars(c)),
  ]),
  empty: 'None in this period.',
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } -%>
