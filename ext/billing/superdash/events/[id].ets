<%
const { date } = require('api'), ui = require('ui')
const { path } = require('billing')
const { event: e, at } = data
-%>
<% if (e.item) { slot('actions', () => { %><%- ui.button({ label: 'Open the customer', icon: 'user', href: path('billing', 'items', e.item) }) %><% }) } -%>
<% if (e.error) { %><%- ui.notice('bad', ui.html(`<strong>${ui.escape(e.error)}</strong><br>`), `The app answered this with an error, so ${at} sends it again.`) %><% } -%>
<%- ui.list([
  ['When', date(e.created)], ['Processor', at], ['About', e.about], ['Result', e.result], ['Kind', e.kind], ['Event id', e.event_id && ui.mono(e.event_id)],
]) %>
