<% const { href } = require('../../_private/records'), ui = require('ui'); const { c, search } = data -%>
<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<%- ui.toolbar(ui.search({ value: search, label: 'Search providers', placeholder: 'Search', clear: href(c, 'sign-in', 'new-provider') })) %>
<%- ui.table({
  columns: ['Provider', 'Name in the API'],
  rows: data.providers.map((p) => [[p.logo ? ui.html(`<img class="provider" src="${p.logo}" alt="">`) : '', ui.link(p.label, href(c, 'sign-in', 'providers', p.name))], p.name]),
  empty: 'No providers found.',
}) %>
