<% const { tryHref } = require('buckets'), Turn = require('turn'), ui = require('ui'), { buckets, list, picked, turns } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<% if (list.models.length) { slot('actions', () => { %><div data-again<% if (!turns.length) { %> hidden<% } %>><%- ui.button({ label: 'New conversation', icon: 'message-circle-plus', href: tryHref('chat', picked) }) %></div><% }) } -%>
<%- ui.lead('How a model answers from your buckets, with the passages each answer came from. Leaving the page ends the conversation.') %>
<%- include('nomodels', { list, what: 'text', then: 'A chat needs one to answer with.' }) %>
<%- include('problem') %>
<% if (list.models.length) { -%>
<form method="post" class="search-chat" data-chat>
<div data-turns aria-live="polite">
<% for (const t of turns) { %><%- Turn(t) %><% } -%>
</div>
<input type="hidden" name="turns" value="<%= JSON.stringify(turns) %>">
<div class="search-ask">
<%- ui.textarea({ 'aria-label': 'Question', name: 'question', rows: 2, required: true, autofocus: true, placeholder: turns.length ? 'A follow-up' : "Ask anything about what's in your buckets", value: data.question }) %>
<%- ui.buttons(
  ui.select({ 'aria-label': 'Answered by', name: 'model', value: data.model, options: list.models.map((m) => ({ value: m.id, label: m.name || m.id })) }),
  buckets.length > 1 ? ui.menu({ label: ui.html(`<span data-picked>${picked.length ? 'Buckets: ' + picked.length : 'Every bucket'}</span>`), icon: 'library', title: 'Buckets to answer from' }, ui.html('<div class="search-pick">' + include('pick', { buckets, picked }) + '</div>')) : '',
  ui.spacer, ui.button({ label: 'Ask', icon: 'send', primary: true })) %>
</div>
</form>
<% } -%>
<script src="<%= asset('/llm-search/chat.js') %>" defer></script>
