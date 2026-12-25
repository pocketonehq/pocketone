<% const { who, me } = data, ui = require('ui') -%>
<% slot('actions', () => { -%>
<%- ui.button({ label: 'Sign out everywhere' + (me ? ' else' : ''), icon: 'log-out', href: `/_/superusers/${who.id}/signout` }) %>
<%- ui.menu({ label: 'More', icon: 'ellipsis' },
  ui.button({ label: 'Open the record', icon: 'file-text', href: '/_/collections/_superusers/records/' + who.id }),
  ui.button({ label: 'Delete superuser', icon: 'trash-2', href: `/_/superusers/${who.id}/delete` })) %>
<% }) -%>
<% if (me) { %><p><small>This is the account you're signed in as.</small></p><% } -%>
<%- include('superuser', { button: 'Save' }) %>
<p><small>A new email or password signs <%= me ? 'you out everywhere but in this browser' : 'them out everywhere' %>.</small></p>
