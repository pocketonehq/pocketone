<% const { query, result, confirm } = data, { count, num } = require('api'), ui = require('ui'), rows = result?.rows ?? [], shown = 250 -%>
<link rel="stylesheet" href="<%= asset('/sql/sql.css') %>">
<form method="post" id="console"<% if (result) { %> data-ran<% } %>>
<input type="hidden" name="asked" value="<%= data.asked %>">
<%- ui.textarea({ 'aria-label': 'Query', name: 'query', value: query, code: 'sql', rows: 8, required: true, autofocus: !result && !confirm, autocomplete: 'off', autocapitalize: 'off', placeholder: 'SELECT * FROM users WHERE verified = true' }) %>
<% if (confirm) { -%>
<input type="hidden" name="confirmed" value="<%= confirm %>">
<div class="under ask" role="alert"><span>Depending on the query, this can break your app, and it may not be possible to undo. Go on only if you know what the query does.</span>
<%- ui.button({ label: 'Execute this query', icon: 'play', danger: true }) %><%- ui.button({ label: 'Cancel', name: 'cancel', value: '1' }) %></div>
<% } else { -%>
<div class="under"><%- ui.button({ label: 'Execute', icon: 'play', primary: true }) %><small data-keys hidden></small>
<span class="spacer"></span>
<details class="menu" id="recent" hidden><summary class="button"><%- ui.icon('history') %>Recent queries</summary><div><ul></ul><p><small>No recent queries.</small></p></div></details></div>
<% } -%>
</form>
<%- include('problem') %>
<% if (result && !result.columns.length) { -%>
<%- ui.notice('ok', 'The query ran.', result.affectedRows ? ` It affected ${count(result.affectedRows, 'row')}.` : '', ' ', ui.muted(`Time: ${num(result.execTime)} ms`)) %>
<% } else if (result) { -%>
<div class="bar"><strong id="count"><%= rows.length ? count(rows.length, 'row') : 'No rows' %></strong><small>Time: <%= num(result.execTime) %> ms</small><span class="spacer"></span><%- rows.length ? ui.button({ label: 'Download as CSV', icon: 'download', type: 'button', id: 'csv', hidden: true }) : '' %></div>
<%- require('./_private/table')({ columns: result.columns, rows: rows.slice(0, shown) }) %>
<% if (rows.length > shown) { %><p><%- ui.button({ label: `Show the other ${num(rows.length - shown)}`, type: 'button', id: 'rest', hidden: true }) %><noscript>The first <%= shown %> are shown.</noscript></p><% } -%>
<%# Data, not a script: sorting, the rest of the rows and the CSV are made of it. Without a < it can't end early. -%>
<script type="application/json" id="result"><%- JSON.stringify({ columns: result.columns.map((c) => c.name), rows }).replace(/</g, '\\u003c') %></script>
<% } -%>
<details><summary>What to know about the console</summary>
<ul>
<li>A result has 1,000 rows at most.</li>
<li>A query can take 3 minutes at most.</li>
<li>Values are shown as the database has them, without any formatting.</li>
<li>You can run several queries at once. Only the result of the last one is shown.</li>
</ul></details>
<%- ui.icons('arrow-up', 'arrow-down', 'x') %>
<script src="<%= asset('/sql/sql.js') %>" defer></script>
<%- include('code') %>
