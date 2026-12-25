<%
const { date } = require('api'), ui = require('ui')
const { path } = require('billing')
const { event: e, at } = data
-%>
<% if (e.item) { slot('actions', () => { %><%- ui.button({ label: 'Open the customer', icon: 'user', href: path('billing', 'items', e.item) }) %><% }) } -%>
<% if (e.error) { %><%- ui.notice('warn', `The app answered this with an error, so ${at} sends it again.`) %><% } -%>
<%- ui.list([
  ['When', date(e.created)], ['Processor', at], ['Event id', e.event_id && ui.mono(e.event_id)], ['Type', e.type], ['Kind', e.kind], ['About', e.about], ['Result', e.result],
  ['Error', e.error],
]) %>
