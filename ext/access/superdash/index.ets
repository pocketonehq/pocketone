<%
const ui = require('ui')
const who = (r) => (r.who === '*' ? 'Every signed-in account' : ['Accounts in ', ui.html('<strong>' + ui.escape(r.who) + '</strong>')])
const only = (r) => (r.where ? [ui.html('<br>'), ui.muted('if '), ui.mono(r.where)] : '')
const can = (r, about) => [
  r.grants.map((g) => ui.html(`<div class="grant" title="${ui.escape(g.name)}"><strong>${ui.escape(g.title)}</strong>${g.wide ? ' ' + ui.badge("everyone's data", 'warn') : ''}${!about && g.description ? '<br><small>' + ui.escape(g.description) + '</small>' : ''}</div>`)),
  about ? ui.muted(about) : '',
]
-%>
<link rel="stylesheet" href="<%= asset('/access/access.css') %>">
<% slot('actions', () => { -%>
<%- ui.button({ label: 'Add permission', icon: 'plus', primary: true, href: '/_/access/new', 'data-panel': true }) %>
<%- ui.menu({ title: 'More' }, ui.button({ label: 'Edit yours as text', icon: 'text-cursor-input', href: '/_/access/text', 'data-panel': true })) %>
<% }) -%>
<%- ui.lead('What accounts may do in the features extensions add. An account has every permission whose row it matches, and superusers can always do everything.') %>
<%- include('problem') %>
<%- ui.table({
  class: 'policy',
  columns: ['Who', 'May use', { label: 'On, or more to do', end: true, unseen: true }],
  rows: [
    ...data.given.map((r) => ({ attrs: r.on ? {} : { class: 'is-off' }, cells: [
      [who(r), only(r)], can(r, r.about),
      ui.form({ method: 'post' }, ui.html(`<button class="switch" role="switch" aria-checked="${r.on}" aria-label="${ui.escape(r.grants.map((g) => g.title).join(', '))}" name="${r.on ? 'off' : 'on'}" value="${ui.escape(r.key)}"></button>`)),
    ] })),
    ...data.own.map((r, i) => [
      [ui.link(who(r), `/_/access/${i + 1}`, { 'data-panel': true }), only(r)], can(r),
      ui.menu({ title: 'More' },
        ui.button({ label: 'Edit', icon: 'pencil', href: `/_/access/${i + 1}`, 'data-panel': true }),
        ui.button({ label: 'Remove', icon: 'trash-2', danger: true, href: `/_/access/${i + 1}/remove`, 'data-panel': 'small' })),
    ]),
  ],
  empty: ui.empty({ title: 'Only superusers have permissions.', icon: 'shield-check' }),
}) %>
<details><summary>Whose data a permission reaches</summary>
<p>Where data belongs to an account, as in Billing, a permission is for the account's own. One marked <strong>everyone's data</strong> reaches every account's.</p>
<p>Something the whole app shares, such as Bulk mail, belongs to no account, so a permission reaches all of it either way.</p>
<p>API tokens and MCP connections can do less than their account, never more.</p>
</details>
