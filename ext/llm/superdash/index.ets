<%
const { link, num, date } = require('api'), { kindLabel, money } = require('./_private/llm'), { dateText, dollars, used } = require('./_private/usage')
const person = require('./_private/person'), ui = require('ui')
const { totals, by, names, numbers } = data
const to = (change, at = '') => link(ctx, { page: '', ...change }) + at
// a choice beside a heading: the current one is a link too, so it reads as one of them
const choice = (label, name, { options, value }, at) => ui.html(`<nav class="llm-choice" aria-label="${label}">` +
  options.map((o) => ui.link(o.label, to({ [name]: o.value }, at), { 'aria-current': o.value === value ? 'true' : undefined })).join('') + '</nav>')
-%>
<link rel="stylesheet" href="<%= asset('/llm/style.css') %>">
<% if (data.start) { -%>
<% if (data.start === 'provider') { -%>
<%- ui.empty({ title: 'No AI provider yet.', text: "Add a company that runs AI models. What your app's calls to them cost is then shown here.", icon: 'sparkles' }, ui.button({ label: 'Add provider', icon: 'plus', primary: true, href: '/_/llm/providers/new', 'data-panel': true })) %>
<% } else { -%>
<%- ui.empty({ title: 'No calls yet.', text: "Once your app calls a model, what it used and cost is shown here.", icon: 'sparkles' }, ui.button({ label: 'See the models', href: '/_/llm/models' })) %>
<% } -%>
<% } else { const periods = ui.views('Period', data.periods.options.map((o) => ({ label: o.label, href: to({ period: o.value }), current: o.value === data.periods.value ? 'true' : false }))) -%>
<% if (data.empty) { -%>
<%- periods %>
<%- ui.empty({ title: 'No calls in this period.', icon: 'chart-column' }) %>
<% } else { -%>
<section class="llm-usage" aria-label="Used and spent">
<div class="top">
<div class="llm-numbers">
<% for (const n of numbers) { const inside = ui.html(`<span>${n.label}</span><strong>${n.text}</strong>${n.note ? `<small>${n.note}</small>` : ''}`) -%>
<% if (data.chart) { %><%- ui.link(inside, to({ show: n.value }), { title: 'Draw it in the chart', 'aria-current': n.value === data.show ? 'true' : undefined }) %><% } else { %><div><%- inside %></div><% } %>
<% } -%>
</div>
<%- periods %>
</div>
<% if (data.chart?.none) { %><p class="none"><%= data.chart.none %></p><% } else if (data.chart) { %><%- ui.chart(data.chart) %><% } -%>
</section>

<div id="where"><%- ui.heading('Where it goes', choice('Group by', 'by', { options: data.groups, value: by.value }, '#where')) %></div>
<%
const columns = [by.label, ...['Spent', 'Calls', 'Used'].map((label) => ({ label, numeric: true, nowrap: true }))]
const row = (r) => [
  by.value === 'model' ? ui.mono(r.key) : by.value === 'subject' ? person({ subject: r.key, names }) : by.value === 'kind' ? kindLabel(r.key) : dateText(r.key),
  money(dollars(r)), [num(r.calls), r.refused ? [ui.html('<br>'), ui.muted(num(r.refused) + ' refused')] : ''], used(r),
]
-%>
<%- ui.table({ columns, rows: data.rows.slice(0, data.first).map(row) }) %>
<% if (data.rows.length > data.first) { -%>
<%- ui.details(`${num(data.rows.length - data.first)} more`, ui.table({ columns, rows: data.rows.slice(data.first).map(row) }), data.rows.length === data.top ? ui.muted(`Only the first ${data.top} are listed.`) : '') %>
<% } -%>

<div id="calls"><%- ui.heading('Latest calls', totals.refused ? choice('Which calls', 'status', { options: data.statuses.options, value: data.statuses.value }, '#calls') : '') %></div>
<%- ui.table({
  columns: [{ label: 'When (UTC)', nowrap: true }, 'Model', 'Person', { label: 'Used', numeric: true, nowrap: true }, { label: 'Cost', numeric: true, nowrap: true }],
  rows: data.calls.map((c) => [
    ui.link(date(c.created), '/_/llm/calls/' + c.id, { 'data-panel': true }),
    [ui.mono(c.model), ui.html('<br>'), ui.muted(kindLabel(c.kind) + (c.refused ? ': ' + c.refused : ''))],
    person({ subject: c.subject, names }),
    c.refused ? '–' : used(c),
    c.refused ? ui.badge('Refused', 'bad') : c.estimated ? ui.html(`<span title="Worked out from the model's listed price">≈ ${ui.escape(money(dollars(c)))}</span>`) : money(dollars(c)),
  ]),
  empty: 'None in this period.',
}) %>
<%- include('pager', { page: data.page, last: data.last, link: (change) => link(ctx, change) + '#calls' }) %>
<% } } -%>
