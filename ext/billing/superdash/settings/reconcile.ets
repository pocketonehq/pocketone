<%
const { count } = require('api'), ui = require('ui')
const { path } = require('billing')
const { found, dryRun } = data
const errors = found?.errors ?? []
const item = (id) => ui.link(ui.mono(id), path('billing', 'items', id))
-%>
<%- include('problem') %>
<p>This reads every item that hasn't ended from its processor again. Where the status or quantity is different there, it saves the processor's, and what the customer has changes with it. Nothing is charged. A dry run only says what would change.</p>
<form method="post"><%- ui.buttons(
  ui.button({ label: 'Reconcile now', icon: 'refresh-cw', primary: true, name: 'action', value: 'reconcile' }),
  ui.button({ label: 'Dry run', name: 'action', value: 'dry' }),
  ui.button({ label: 'Back', href: '/_/billing/settings' }),
) %></form>
<% if (found) { -%>
<%- ui.notice(errors.length ? 'warn' : 'ok', `${dryRun ? 'Would change' : 'Changed'} ${found.changed.length} of ${found.checked} checked${errors.length ? `; ${count(errors.length, 'error')}` : ''}.`) %>
<% if (found.changed.length || errors.length) { -%>
<%- ui.table({
  columns: ['Item', dryRun ? 'Would change' : 'Changed'],
  rows: [
    ...errors.slice(0, 100).map((e) => [item(e.item), [ui.badge('Error', 'bad'), ' ', e.error]]),
    ...found.changed.slice(0, 100).map((c) => [item(c.item), `${c.before} → ${c.after}`]),
  ],
}) %>
<% if (Math.max(errors.length, found.changed.length) > 100) { %><p><small>Only the first 100 of each are shown.</small></p><% } -%>
<% } } -%>
