<%# The buttons beside a bucket's title: b. %>
<% const { href, tryHref } = require('buckets'), ui = require('ui') -%>
<% if (b.documents) { %><%- ui.button({ label: 'Try it', icon: 'search', href: tryHref('search', [b.name]) }) %><% } %>
<% if (b.sources) { %><%- ui.button({ label: 'Add source', icon: 'plus', primary: true, href: href(b.name, 'add'), 'data-panel': true }) %><% } -%>
<%- ui.menu({ title: 'More' },
  ui.button({ label: 'Settings', icon: 'settings-2', href: href(b.name, 'settings'), 'data-panel': true }),
  ui.button({ label: 'Delete bucket', icon: 'trash-2', danger: true, href: href(b.name, 'delete'), 'data-panel': 'small' })) %>
