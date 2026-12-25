<%# A view's query run without saving it (schema.ts: tryQuery), and what PocketBase asks of one. -%>
<div data-result role="status"><% if (data.tried) { const { problem, sample } = data.tried -%>
<% if (problem) { %><pre class="err"><%= problem %></pre>
<% } else if (!sample.length) { %><p class="done">The query works, and finds nothing now.</p>
<% } else { %><p class="done">The query works. This is some of what it finds:</p><pre><%= JSON.stringify(sample, null, 2) %></pre><% } -%>
<% } %></div>
<details><summary>What a query needs</summary>
<ul>
<li>A column called <code>id</code>, different in every row. When there's none to use, <code>(ROW_NUMBER() OVER()) as id</code> makes one.</li>
<li>Every column by its name: <code>*</code> doesn't work.</li>
<li>A name for anything calculated, such as <code>MAX(balance) as maxBalance</code>, with brackets around it when it has several parts: <code>(MAX(balance) + 1) as maxBalance</code>.</li>
<li>A <code>UNION</code> goes inside a subquery.</li>
</ul></details>
