<%
const { num } = require('api'), { prices } = require('../_private/models'), ui = require('ui'), m = data.model
-%>
<% if (m.description) { %><%- ui.lead(m.description) %><% } -%>
<%- ui.list([
  ['Name in calls', ui.copy(m.id)],
  ['Price', prices(m).map((p, i) => [i ? ui.html('<br>') : '', p.text + (p.per ? ' ' + p.per : ''), ' ', ui.muted(p.source === 'measured' ? 'what this app was billed' : 'listed')])],
  ['Kind', data.kind],
  ['Size', m.size],
  ['Context', m.contextTokens ? num(m.contextTokens) + ' tokens' : ''],
  ['Can do', [m.reasoning && 'reasoning', ...(m.features ?? [])].filter(Boolean).join(', ')],
  ['Languages', m.languages?.join(', ')],
].filter(([, v]) => !Array.isArray(v) || v.length)) %>
