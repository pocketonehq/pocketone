<%
const L = require('./_private/logs'), { log } = data
const rows = [{ key: 'id', text: log.id }, { key: 'level', text: L.level(log.level), copy: log.level }, { key: 'created', text: log.created }, { key: 'message', text: log.message },
  ...L.details(log).map((d) => ({ ...d, key: 'data.' + d.key }))]
-%>
<div class="bar"><button type="button" data-copy-from="json">Copy JSON</button> <a class="button" href="/_/logs/download?id=<%= encodeURIComponent(log.id) %>">Download JSON</a></div>
<div class="scroll"><table><tbody>
<% rows.forEach((r, i) => { -%>
<tr><th scope="row"><%= r.key %></th><td><% if (r.text === '') { %><span class="muted">N/A</span><% } else if (r.code) { %><pre id="value-<%= i %>"><%= r.text %></pre><% } else { %><span id="value-<%= i %>"<% if (r.key === 'data.error') { %> class="wrong"<% } %>><%= r.text %></span><% } %></td>
<td><% if (r.text !== '') { %><button type="button" <% if (r.copy !== undefined) { %>data-copy="<%= r.copy %>"<% } else { %>data-copy-from="value-<%= i %>"<% } %> aria-label="Copy <%= r.key %>">Copy</button><% } %></td></tr>
<% }) -%>
</tbody></table></div>
<details><summary>As JSON</summary><pre id="json"><%= JSON.stringify(log, null, 2) %></pre></details>
