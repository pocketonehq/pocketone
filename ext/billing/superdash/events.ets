<% const ui = require('ui'); const { errors, processor, q, rows } = data -%>
<link rel="stylesheet" href="<%= asset('/billing/billing.css') %>">
<% if (!data.any) { -%>
<%- ui.empty({ title: 'Nothing here yet.', text: 'Each time a payment processor tells the app about a payment or a subscription, it is logged here.', icon: 'webhook' }) %>
<% } else { -%>
<% if (rows.length || q || processor) { -%>
<%- ui.search({ value: q, label: 'Search events', placeholder: 'Type, subscription or order id, result', clear: '/_/billing/events' + (errors ? '?errors=on' : ''), fields: { errors: errors && 'on' } },
  data.options.length > 1 ? ui.select({ name: 'processor', value: processor, 'aria-label': 'Processor', options: [{ value: '', label: 'Any processor' }, ...data.options] }) : '') %>
<% } -%>
<% if (rows.length) { -%>
<%- include('events', { ctx, rows }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% } else { -%>
<%- ui.empty({ title: q || processor ? 'No events match.' : 'No errors.', text: q || processor ? undefined : 'The app handled everything the processors told it.' }) %>
<% } } -%>
