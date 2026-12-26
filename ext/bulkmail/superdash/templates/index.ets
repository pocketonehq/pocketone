<% const { about, badge, minute } = require('../_private/bits'), { templateHref } = require('../_private/mail'), { num } = require('api'), ui = require('ui'), { rows } = data
const add = ui.button({ label: 'New template', icon: 'plus', primary: true, href: '/_/bulkmail/templates/new', 'data-panel': true })
-%>
<% if (rows.length) { -%>
<% slot('actions', () => { %><%- add %><% }) -%>
<p class="lead">Mail your code sends to one person at a time, such as a welcome. For one message to many people, use a <a href="/_/bulkmail/">campaign</a>.</p>
<% } -%>
<%- ui.table({
  columns: ['Name', 'Status', { label: 'Sends in 7 days', numeric: true }, { label: 'Edited', nowrap: true }],
  rows: rows.map((t) => [[ui.link(t.name, templateHref(t.id)), ui.html('<br>'), ui.muted(about(t))], badge(t.paused ? 'paused' : 'active'), num(t.sends), minute(t.updated)]),
  empty: ui.empty({ title: 'No mail templates yet', text: 'A template is mail your code sends to one person at a time, such as a welcome when an account is verified.', icon: 'mail-plus' }, add),
}) %>
