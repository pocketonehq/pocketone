<% const { who, me } = data, ui = require('ui') -%>
<% slot('actions', () => { -%>
<%- ui.menu({ title: 'More' },
  ui.button({ label: 'Sign out everywhere' + (me ? ' else' : ''), icon: 'log-out', href: `/_/superusers/${who.id}/signout` }),
  ui.button({ label: 'Open the record', icon: 'file-text', href: '/_/collections/_superusers/records/' + who.id }),
  ui.button({ label: 'Delete superuser', icon: 'trash-2', danger: true, href: `/_/superusers/${who.id}/delete` })) %>
<% }) -%>
<%- ui.lead(me ? "This is the account you're signed in as. " : '', `A new email or password signs ${me ? 'you out everywhere but in this browser' : 'them out everywhere'}.`) %>
<%- include('superuser', { button: 'Save' }) %>
