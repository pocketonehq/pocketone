<%
const { date } = require('api')
const { path } = require('billing')
const { event: e, at } = data
const rows = [['When', date(e.created)], ['Processor', at], ['Event id', e.event_id], ['Type', e.type], ['Kind', e.kind], ['About', e.about], ['Result', e.result], ['Error', e.error]]
-%>
<div class="scroll"><table><tbody>
<% for (const [name, value] of rows) { if (value) { %><tr><th scope="row"><%= name %></th><td<% if (name === 'Error') { %> class="wrong"<% } %>><%= value %></td></tr>
<% } } -%>
</tbody></table></div>
<% if (e.item) { %><p><a href="<%= path('billing', 'items', e.item) %>">Open the customer</a></p><% } -%>
<% if (e.error) { %><p>The app answered this with an error, so <%= at %> sends it again.</p><% } -%>
