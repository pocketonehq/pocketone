<% const Turn = require('turn'), ui = require('ui'), { list, turns } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<% if (list.models.length) { slot('actions', () => { %><%- ui.button({ label: 'New conversation', icon: 'message-circle-plus', href: '/_/llm-search/chat' }) %><% }) } -%>
<p>See how a model answers from your buckets, as your pages would call it: <code>$llm.text</code> with <code>enrich</code>. Each question runs a search, and the answer cites the passages it finds. Leaving the page ends the conversation.</p>
<div data-load="/_/llm-search/notice"></div>
<%- include('nomodels', { list, what: 'text', then: 'A chat needs one to answer with.' }) %>
<%- include('problem') %>
<% if (list.models.length) { -%>
<form method="post" action="/_/llm-search/chat" data-chat>
<%- ui.select({ label: 'Answered by', name: 'model', value: data.model, options: list.models.map((m) => ({ value: m.id, label: m.name || m.id })) }) %>
<%- include('pick', { buckets: data.buckets, picked: data.picked }) %>
<div class="turns" data-turns aria-live="polite">
<% for (const t of turns) { %><%- Turn(t) %><% } -%>
</div>
<input type="hidden" name="turns" value="<%= JSON.stringify(turns) %>">
<%- ui.textarea({ label: 'Question', name: 'question', rows: 2, required: true, placeholder: "Ask anything about what's in your buckets", value: data.question }) %>
<%- ui.buttons(ui.button({ label: 'Ask', icon: 'send', primary: true })) %>
</form>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
<script src="<%= asset('/llm-search/chat.js') %>" defer></script>
