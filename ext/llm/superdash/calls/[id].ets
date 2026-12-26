<%
const { date, num } = require('api'), { kindLabel, money } = require('../_private/llm'), person = require('../_private/person'), ui = require('ui')
const c = data.call, some = (n, more = '') => (n ? num(n) + more : '')
-%>
<% if (c.refused) { %><%- ui.notice('bad', 'Refused: ' + c.refused) %><% } -%>
<%- ui.list([
  ['Cost', c.refused ? '' : money(c.cost / 1e6) + (c.estimated ? ", worked out from the model's listed price" : '')],
  ['Input tokens', some(c.input, c.cached ? `, ${num(c.cached)} of them cached` : '')],
  ['Output tokens', some(c.output)],
  ['Seconds of audio or video', some(c.seconds)],
  ['Kind', kindLabel(c.kind)],
  ['Model', ui.mono(c.model)],
  ['Person', person({ subject: c.subject, names: data.names })],
  ['When (UTC)', date(c.created)],
  ['Made through', { go: "The app's own code", http: 'The HTTP API', mcp: 'MCP', internal: 'An extension in the app' }[c.via] ?? c.via],
  ['Job', c.job],
  ['ID', c.id],
]) %>
