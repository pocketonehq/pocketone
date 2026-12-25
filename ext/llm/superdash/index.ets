<%
const { num, date } = require('api'), { kindLabel, money } = require('./_private/llm'), { dateText, dollars, used } = require('./_private/usage')
const person = require('./_private/person'), chart = require('chart')
const { totals, by, names } = data
-%>
<p class="muted">What your app's calls used and cost. Days, months and times are in UTC.</p>
<form class="bar">
<% for (const c of data.choices) { -%>
<label><%= c.label %> <select name="<%= c.name %>"><% for (const o of c.options) { %><option value="<%= o.value %>"<% if (o.value === c.value) { %> selected<% } %>><%= o.label %></option><% } %></select></label>
<% } -%>
<button>Show</button>
</form>
<div class="tiles">
<div class="tile"><span class="muted">Spent</span><strong><%= money(dollars(totals)) %></strong></div>
<div class="tile"><span class="muted">Calls</span><strong><%= num(totals.calls) %></strong></div>
<div class="tile"><span class="muted">Refused</span><strong><%= num(totals.refused) %></strong></div>
</div>
<% if (data.empty) { -%>
<p>No calls in this period.<% if (!data.providers) { %> <a href="/_/llm/providers">Add a provider</a> to call its models.<% } %></p>
<% } else { -%>
<% if (data.chart) { %><h2><%= data.chart.title %></h2>
<% if (data.chart.none) { %><p class="muted"><%= data.chart.none %></p><% } else { %><%- chart(data.chart) %><% } } -%>
<h2>Where it goes</h2>
<div class="scroll"><table>
<thead><tr><th scope="col"><%= by.label %></th><th scope="col">Spent</th><th scope="col">Calls</th><th scope="col">Used</th><th scope="col">Refused</th></tr></thead>
<tbody>
<% for (const r of data.rows) { -%>
<tr><td><% if (by.value === 'model') { %><code><%= r.key %></code><% } else if (by.value === 'subject') { %><%- person({ subject: r.key, names }) %><% } else { %><%= by.value === 'kind' ? kindLabel(r.key) : dateText(r.key) %><% } %></td><td><%= money(dollars(r)) %></td><td><%= num(r.calls) %></td><td><%= used(r) %></td><td><%= r.refused ? num(r.refused) : '–' %></td></tr>
<% } -%>
</tbody></table></div>
<% if (data.rows.length === data.top) { %><p class="muted">Only the first <%= data.top %> are listed.</p><% } -%>
<h2>Latest calls</h2>
<% if (!data.calls.length) { -%>
<p class="muted">None in this period.</p>
<% } else { -%>
<div class="scroll"><table>
<thead><tr><th scope="col">When (UTC)</th><th scope="col">Model</th><th scope="col">Person</th><th scope="col">Used</th><th scope="col">Cost</th></tr></thead>
<tbody>
<% for (const c of data.calls) { -%>
<tr><td class="line"><a href="/_/llm/calls/<%= c.id %>"><%= date(c.created) %></a></td><td><code><%= c.model %></code><br><span class="muted"><%= kindLabel(c.kind) %></span><% if (c.refused) { %><p class="wrong"><%= c.refused %></p><% } %></td><td><%- person({ subject: c.subject, names }) %></td>
<% if (c.refused) { %><td>–</td><td>Refused</td><% } else { %><td><%= used(c) %></td><td<% if (c.estimated) { %> title="Worked out from the model's listed price"<% } %>><%= c.estimated ? '≈ ' : '' %><%= money(dollars(c)) %></td><% } %></tr>
<% } -%>
</tbody></table></div>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } } -%>
