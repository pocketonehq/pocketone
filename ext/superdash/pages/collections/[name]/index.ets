<%
const R = require('../_private/records')
const value = require('../_private/value')
const { c, rows, total, page, last, sort, link, search } = data
const n = (x) => String(x).replace(/\B(?=(\d{3})+$)/g, ',')
const first = (page - 1) * data.perPage + 1
-%>
<link rel="stylesheet" href="<%= asset('/collections/collections.css') %>">
<div class="bar">
<form role="search"><input type="search" name="q" value="<%= search %>" placeholder="Search, or a filter such as created > '2026-01-01'" aria-label="Search <%= c.name %>" data-words="filter" data-collection="<%= c.id %>">
<% if (sort) { %><input type="hidden" name="sort" value="<%= sort %>"><% } %><button>Search</button></form>
<% if (search) { %><a href="<%= link({ q: '' }) %>">Clear</a><% } %>
<% if (!c.view) { %><a class="button primary" href="<%= R.href(c, 'new') %>">New record</a><% } %>
<a class="button" href="/_/api-preview/<%= c.name %>">API preview</a>
</div>
<div class="list-options">
<% if (data.all.length > 1) { const off = data.all.length - data.columns.length -%>
<details class="columns"><summary>Columns<% if (off) { %> (<%= off %> hidden)<% } %></summary>
<form method="post"><div class="choices">
<% for (const f of data.all) { if (f.name === 'id') continue %><label class="check"><input type="checkbox" name="column" value="<%= f.name %>"<% if (data.columns.includes(f)) { %> checked<% } %>> <%= f.name %></label>
<% } -%>
</div><button>Show these</button> <span class="muted">Only in this browser.</span></form></details>
<% } -%>
<details class="recent" data-collection="<%= c.id %>" data-search="<%= data.problem ? '' : search %>" hidden><summary>Recent searches</summary><ul></ul></details>
</div>
<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p>
<% } else { -%>
<p class="muted"><%= total === 0 ? (search ? 'No records match' : 'No records') : total === 1 ? '1 record' : last > 1 ? `${n(first)} to ${n(first + rows.length - 1)} of ${n(total)} records` : `${n(total)} records` %></p>
<% } -%>
<% if (rows.length) { -%>
<form action="<%= R.href(c, 'delete') %>">
<input type="hidden" name="back" value="<%= link({ page }) %>">
<div class="scroll"><table>
<thead><tr><th class="tick"><input type="checkbox" data-all aria-label="Select every record on this page"></th>
<% for (const f of data.columns) { const at = sort.replace(/^-/, '') === f.name, down = at && sort[0] === '-' -%>
<th scope="col"<% if (at) { %> aria-sort="<%= down ? 'descending' : 'ascending' %>"<% } %>><a href="<%= link({ sort: at && !down ? '-' + f.name : f.name }) %>"><%= f.name %></a><% if (at) { %> <%= down ? '↓' : '↑' %><% } %></th>
<% } -%>
</tr></thead>
<tbody>
<% for (const rec of rows) { -%>
<tr><td class="tick"><input type="checkbox" name="id" value="<%= rec.id %>" aria-label="Select <%= rec.id %>"></td>
<% for (const f of data.columns) { -%>
<td<% if (f.name === 'id' || f.type === 'date' || f.type === 'autodate') { %> class="line"<% } %>><% if (f.name === 'id') { %><a href="<%= R.recordHref(c, rec.id) %>"><%= rec.id %></a><% } else { %><%- value({ ctx, c, f, rec }) %><% } %></td>
<% } -%>
</tr>
<% } -%>
</tbody></table></div>
<div class="bar foot">
<% if (!c.view) { %><button data-needs-tick>Delete selected</button><% } %>
<button data-needs-tick formaction="<%= R.href(c, 'download') %>">Download selected as JSON</button>
<% if (last > 1) { -%>
<nav class="pager" aria-label="Pages of records">
<% if (page > 1) { %><a href="<%= link({ page: page - 1 }) %>" rel="prev">Previous</a><% } %>
<span class="muted">Page <%= n(page) %> of <%= n(last) %></span>
<% if (page < last) { %><a href="<%= link({ page: page + 1 }) %>" rel="next">Next</a><% } %>
</nav>
<% } -%>
</div>
</form>
<% } else if (page > 1) { -%>
<p><a href="<%= link({ page: 1 }) %>">Go to the first page</a></p>
<% } -%>
<script src="<%= asset('/collections/records.js') %>"></script>
<script src="<%= asset('/collections/words.js') %>" defer></script>
