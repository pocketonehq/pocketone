<% const { query, result, confirm } = data, { count, num } = require('api'), rows = result?.rows ?? [], shown = 250 -%>
<link rel="stylesheet" href="<%= asset('/sql/sql.css') %>">
<form method="post" class="sql"<% if (result) { %> data-ran<% } %>>
<input type="hidden" name="asked" value="<%= data.asked %>">
<label for="query">Query</label>
<textarea id="query" name="query" class="code" data-code="sql" rows="8" required spellcheck="false" autocomplete="off" autocapitalize="off" placeholder="EXPLAIN QUERY PLAN SELECT * FROM users WHERE verified = true">
<%= query %></textarea>
<% if (confirm) { -%>
<input type="hidden" name="confirmed" value="<%= confirm %>">
<div class="err" role="alert">Depending on the query, this can break your app, and it may not be possible to undo. Go on only if you know what the query does.</div>
<div class="bar"><button class="danger">Execute this query</button> <button name="cancel" value="1">Cancel</button></div>
<% } else { -%>
<div class="bar"><button class="primary">Execute</button></div>
<% } -%>
</form>
<details class="recent" hidden><summary>Recent queries</summary><ul></ul><p class="muted">No recent queries.</p></details>
<details><summary>What to know about the console</summary>
<ul>
<li>A result has 1,000 rows at most.</li>
<li>A query can take 3 minutes at most.</li>
<li>Values are shown as the database has them, without any formatting.</li>
<li>You can run several queries at once. Only the result of the last one is shown.</li>
</ul></details>
<% if (data.problem) { -%>
<pre class="err" role="alert"><%= [data.problem, ...data.more].join('\n') %></pre>
<% } -%>
<% if (result && !result.columns.length) { -%>
<p class="done" role="status">The query ran.<% if (result.affectedRows) { %> It affected <%= count(result.affectedRows, 'row') %>.<% } %> <span class="muted">Time: <%= num(result.execTime) %> ms</span></p>
<% } else if (result) { -%>
<div class="bar"><span role="status"><%= rows.length ? count(rows.length, 'row') : 'No rows' %></span> <span class="muted">Time: <%= num(result.execTime) %> ms</span>
<% if (rows.length) { %><button type="button" class="csv" hidden>Download as CSV</button><% } %></div>
<div class="scroll"><%- require('./_private/table')({ columns: result.columns, rows: rows.slice(0, shown) }) %></div>
<% if (rows.length > shown) { %><p><button type="button" class="rest" hidden>Show the other <%= num(rows.length - shown) %></button><noscript>The first <%= shown %> are shown.</noscript></p><% } -%>
<%# Data, not a script: sorting, the rest of the rows and the CSV are made of it. Without a < it can't end early. -%>
<script type="application/json" id="result"><%- JSON.stringify({ columns: result.columns.map((c) => c.name), rows }).replace(/</g, '\\u003c') %></script>
<% } -%>
<script src="<%= asset('/sql/sql.js') %>" defer></script>
<%- include('code') %>
