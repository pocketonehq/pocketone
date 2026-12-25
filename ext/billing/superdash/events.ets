<% const { count } = require('api'), ui = require('ui'); const { errors, processor } = data -%>
<%- ui.toolbar(ui.form({},
  ui.select({ name: 'processor', value: processor, 'aria-label': 'Processor', options: [{ value: '', label: 'Any processor' }, ...data.options.map((p) => ({ value: p.name, label: p.title || p.name }))] }),
  ui.checkbox({ label: 'Errors only', name: 'errors', checked: errors }),
  ui.button({ label: 'Show' }),
)) %>
<% if (data.total) { %><p><small><%= count(data.total, 'event') %></small></p><% } -%>
<%- include('events', { rows: data.rows, none: errors || processor ? 'No events match.' : 'No webhook events yet.' }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
