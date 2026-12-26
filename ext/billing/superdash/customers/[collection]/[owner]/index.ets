<%
const { date, num } = require('api'), ui = require('ui')
const { customerHref, kinds, path, tone, words } = require('billing')
const { offered, processor } = require('customer')
const { c } = data
const totals = Object.entries(c.totals ?? {})
-%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% const grant = c.account ? [ui.button({ label: 'Grant a SKU', icon: 'plus', primary: true, href: customerHref(c.collection, c.id, 'grant'), 'data-panel': true })] : [] -%>
<% if (c.account) { slot('actions', () => { -%>
<%- c.items.length ? grant : '' %>
<%- ui.menu({ title: 'More' }, ui.button({ label: 'Open the account', icon: 'user', href: path('collections', c.collection, 'records', c.id) })) %>
<% }) } else { -%>
<%- ui.notice('warn', 'This account was deleted. Its items are still here.') %>
<% } -%>
<% if (!c.items.length) { -%>
<%- ui.empty({ title: 'They have bought nothing yet.', text: 'You can give them a SKU without a payment.', icon: 'package' }, ...grant) %>
<% } else { -%>
<p class="lead billing-has"><% if (totals.length) { %>Has now: <% for (const [name, n] of totals) { %><span class="badge"><span><%= name %></span> <strong><%= typeof n === 'number' ? num(n) : JSON.stringify(n) %></strong></span> <% } } else { %>Nothing they have gives them anything now.<% } %></p>
<%- ui.table({
  columns: ['Item', 'Status', { label: 'Renews or ends', nowrap: true }, 'Gives now', { label: 'Actions', end: true, unseen: true }],
  rows: c.items.map((it) => [offered(c, it), it]).map(([can, it]) => [
    [ui.html('<strong>'), it.sku, ui.html('</strong>'), it.quantity > 1 ? ` × ${it.quantity}` : '',
      ui.html('<span class="billing-more">'), ui.muted(kinds[it.kind], it.processor ? ` · ${processor(ctx, it)} ` : '', it.externalId ?? ''), ui.html('</span>'),
      it.note ? [ui.html('<span class="billing-more">'), ui.muted('Note: ' + it.note), ui.html('</span>')] : ''],
    ui.badge(words(it.status), tone(it.status)),
    date(it.endsAt || it.renewsAt).slice(0, 10),
    c.sources.filter((s) => s.item === it.id).map((s) => `${s.name} ${s.amount}`).join(', ') || ui.muted('nothing'),
    can.length ? ui.menu({ title: 'Actions for ' + it.sku }, ...can.map((a) => ui.button({ label: a.label, href: a.href, danger: a.danger, 'data-panel': 'small' }))) : '',
  ]),
}) %>
<% } -%>
