<%
const { date, num } = require('api'), { kindLabel, money } = require('../_private/llm'), person = require('../_private/person')
const c = data.call
const rows = [['When (UTC)', date(c.created)], ['Kind', kindLabel(c.kind)], ['Model', c.model], ['Made through', { go: "The app's own code", http: 'The HTTP API', mcp: 'MCP' }[c.via] ?? c.via]]
if (!c.refused) {
  rows.push(['Input tokens', num(c.input) + (c.cached ? `, ${num(c.cached)} of them cached` : '')], ['Output tokens', num(c.output)], ['Seconds of audio or video', num(c.seconds)],
    ['Cost', money(c.cost / 1e6) + (c.estimated ? ", worked out from the model's listed price" : '')])
}
rows.push(['Job', c.job], ['ID', c.id])
-%>
<% if (c.refused) { %><p class="err">Refused: <%= c.refused %></p><% } -%>
<div class="scroll"><table><tbody>
<tr><th scope="row">Person</th><td><%- person({ subject: c.subject, names: data.names }) %></td></tr>
<% for (const [label, value] of rows) { if (value) { %><tr><th scope="row"><%= label %></th><td><%= value %></td></tr>
<% } } -%>
</tbody></table></div>
