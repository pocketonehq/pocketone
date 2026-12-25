<%
const { date, num } = require('api'), ui = require('ui')
const { customerHref, path, tone, words } = require('billing')
const { offered, processor } = require('customer')
const { c } = data
const totals = Object.entries(c.totals ?? {})
-%>
<% if (c.account) { slot('actions', () => { -%>
<%- ui.button({ label: 'Open record', icon: 'user', href: path('collections', c.collection, 'records', c.id) }) %>
<%- ui.button({ label: 'Grant a SKU', icon: 'plus', primary: true, href: customerHref(c.collection, c.id, 'grant') }) %>
<% }) } else { -%>
<%- ui.notice('warn', 'This account was deleted. Its items are still here.') %>
<% } -%>
<h2>Entitlements</h2>
<% if (totals.length) { %><%- ui.stats(...totals.map(([name, n]) => ui.stat(name, typeof n === 'number' ? num(n) : JSON.stringify(n)))) %><% } else { %><p><small>Nothing active.</small></p><% } -%>
<h2>Items</h2>
<%- ui.table({
  columns: [{ label: 'SKU', nowrap: true }, 'Kind', 'Status', { label: 'Quantity', numeric: true }, 'Processor', { label: 'Renews / ends', nowrap: true }, 'Note', { label: 'Actions', end: true, unseen: true }],
  rows: c.items.map((it) => [offered(c, it), it]).map(([can, it]) => [
    [ui.mono(it.sku), it.active ? '' : [' ', ui.muted('(inactive)')]],
    it.kind,
    ui.badge(words(it.status), tone(it.status)),
    it.quantity,
    it.processor ? [processor(ctx, it), ui.html('<br>'), ui.muted(it.externalId)] : ui.muted('manual'),
    date(it.endsAt || it.renewsAt),
    it.note,
    can.length ? ui.menu({ title: 'Actions for ' + it.sku }, ...can.map((a) => ui.button({ label: a.label, href: a.href, danger: a.danger }))) : '',
  ]),
  empty: 'No items.',
}) %>
