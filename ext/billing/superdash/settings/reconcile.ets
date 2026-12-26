<%
const { count } = require('api'), ui = require('ui')
const { path } = require('billing')
const { found, dryRun } = data
const errors = found?.errors ?? []
const item = (id) => ui.link(ui.mono(id), path('billing', 'items', id))
const again = !found || !dryRun
-%>
<%- include('problem') %>
<% if (!found) { -%>
<p>This reads everything that hasn't ended from its processor again. Where the status or quantity is different there, it saves the processor's, and what the customer has changes with it. Nothing is charged.</p>
<% } else { -%>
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
<form method="post"><%- ui.buttons(
  again ? ui.button({ label: found ? 'Compare again' : 'See what would change', primary: !found, name: 'action', value: 'dry' }) : '',
  !found || (dryRun && found.changed.length) ? ui.button({ label: found ? 'Change them' : 'Compare and correct', primary: !!found, name: 'action', value: 'reconcile' }) : '',
  ui.button({ label: found ? 'Close' : 'Cancel', href: '/_/billing/settings', 'data-back': true }),
) %></form>
