<% const ui = require('ui'); const { customerHref } = require('billing'); const { accounts, q, rows, status } = data -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% const some = rows.length || q || status -%>
<% const grant = (more) => data.canGrant ? [ui.button({ label: 'Grant a SKU', icon: 'plus', primary: true, href: '/_/billing/customers/grant', 'data-panel': true, ...more })] : [] -%>
<% if (!some) { -%>
<%- ui.empty({ title: 'Nobody has bought anything yet.', text: data.canGrant ? 'You can also give an account a SKU without a payment.' : undefined, icon: 'users' }, ...grant()) %>
<% } else { -%>
<% slot('actions', () => { %><%- grant() %><% }) -%>
<%- ui.search({ value: q, label: 'Search customers', placeholder: 'Email, SKU, account or subscription id', clear: '/_/billing/customers' },
  ui.select({ name: 'status', value: status, 'aria-label': 'Status', options: [{ value: '', label: 'Any status' }, ...data.options] })) %>
<% if (rows.length) { -%>
<%- include('items', { ctx, rows, names: data.names }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } else if (!accounts.length) { -%>
<%- ui.empty({ title: 'No customers match.' }, ui.button({ label: 'Show all', href: '/_/billing/customers' })) %>
<% } -%>
<% if (accounts.length) { -%>
<h2>Accounts that have bought nothing</h2>
<%- ui.table({ columns: ['Account', 'Id'], rows: accounts.map((a) => [ui.link(a.email || a.id, customerHref(a.collectionId, a.id)), ui.mono(a.id)]) }) %>
<% } } -%>
