<%
const ui = require('ui'); const { short } = require('billing')
const { checkout, processors } = data.procs, { info, values, was } = data.settings ?? {}
const only = (...keys) => ({ fields: info.fields.filter((f) => keys.includes(f.key)), values, errors: data.errors })
-%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<%- include('problem') %>
<div class="billing-form">
<%- ui.table({
  columns: ['Payment processor', 'Status', 'Sales tax and disputes'],
  rows: processors.map((p) => [
    [p.setupUrl ? ui.link(short(p), p.setupUrl) : [ui.html(`<strong>${ui.escape(short(p))}</strong><br>`), ui.muted('Webhook address: '), ui.copy(p.webhookUrl)]],
    [
      p.configured ? ui.badge('Connected', 'ok') : p.setupUrl && !processors.some((x) => x.configured) ? ui.button({ label: 'Connect', small: true, href: p.setupUrl, 'aria-label': 'Connect ' + short(p) }) : ui.muted('Not connected'),
      p.configured && p.sandbox ? [' ', ui.badge('Test mode', 'warn')] : '',
      p.name === checkout ? [' ', ui.badge('Takes checkouts', 'info')] : '',
    ],
    p.merchantOfRecord ? 'Handled by ' + short(p) : 'Handled by you',
  ]),
  empty: ui.empty({ title: 'No payment processor is installed.', text: "To sell, add a processor extension (Stripe, Paddle or Creem) to this app's build. Manual grants work without one.", icon: 'credit-card' }),
}) %>
</div>
<% if (data.settings) { -%>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset><legend>Checkout</legend>
<%- include('inputs', only('checkoutProcessor', 'payFirst')) %>
</fieldset>
<fieldset><legend>Where buyers go next</legend>
<%- include('inputs', only('successUrl', 'cancelUrl')) %>
</fieldset>
<fieldset><legend>Subscriptions</legend>
<%- include('inputs', only('proration')) %>
<input type="hidden" name="has.reconcile" value="1">
<%- ui.toggle({ label: 'Compare with the processors every day', name: 'reconcile', checked: values.reconcile, help: ["Corrects a purchase whose status or quantity is different there. ", ui.link('Compare now', '/_/billing/settings/reconcile', { 'data-panel': true })] }) %>
</fieldset>
<details<% if (data.problem) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', only('ownerCollection')) %>
<% for (const n of data.notices) { %><p class="help"><%= n.text %><% if (n.copy) { %> <%- ui.copy(n.copy) %><% } if (n.href) { %> <a href="<%= n.href %>"><%= n.title %> settings</a><% } %></p>
<% } -%>
</details>
<%- ui.buttons(ui.button({ label: 'Save', primary: true })) %>
</form>
<% } else { -%>
<p><small>Settings need the Settings extension (ext/settings).</small> <a href="/_/billing/settings/reconcile" data-panel>Compare with the processors</a></p>
<% } -%>
