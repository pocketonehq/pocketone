<% const { count } = require('api'), ui = require('ui'); const { customerHref } = require('billing'); const { q, status } = data -%>
<%- ui.toolbar(
  ui.form({ role: 'search' },
    ui.input({ type: 'search', name: 'q', value: q, placeholder: 'Email, account id, subscription or customer id', 'aria-label': 'Search customers' }),
    ui.select({ name: 'status', value: status, 'aria-label': 'Status', options: [{ value: '', label: 'Any status' }, ...data.options.map(([value, label]) => ({ value, label }))] }),
    ui.button({ label: 'Search', icon: 'search' })),
  q || status ? ui.link('Clear', '/_/billing/customers') : '',
) %>
<% if (data.accounts.length) { -%>
<h2>Accounts</h2>
<%- ui.table({ columns: ['Account', 'Id'], rows: data.accounts.map((a) => [ui.link(a.email || a.id, customerHref(a.collectionId, a.id)), ui.mono(a.id)]) }) %>
<h2>Purchases and grants</h2>
<% } -%>
<% if (data.total) { %><p><small><%= count(data.total, 'item') %></small></p><% } -%>
<%- include('items', { rows: data.rows, none: q || status ? 'No items match.' : 'Nobody has bought anything yet.' }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
