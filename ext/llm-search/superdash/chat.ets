<% const Turn = require('turn'), { list, turns } = data -%>
<link rel="stylesheet" href="<%= asset('/llm-search/style.css') %>">
<p class="muted">See how a model answers from your buckets, as your pages would call it: <code>$llm.text</code> with <code>enrich</code>. Each question runs a search, and the answer cites the passages it finds. Leaving the page ends the conversation.</p>
<div data-load="/_/llm-search/notice"></div>
<%- include('nomodels', { list, what: 'text', then: 'A chat needs one to answer with.' }) %>
<%- include('problem') %>
<% if (list.models.length) { -%>
<form method="post" action="/_/llm-search/chat" data-chat>
<%- include('pick', { buckets: data.buckets, picked: data.picked }) %>
<div class="bar"><label for="model">Answered by</label>
<select id="model" name="model">
<% for (const m of list.models) { %><option value="<%= m.id %>"<% if (m.id === data.model) { %> selected<% } %>><%= m.name || m.id %></option><% } %>
</select>
<a class="button" href="/_/llm-search/chat">New conversation</a></div>
<div data-turns aria-live="polite">
<% for (const t of turns) { %><%- Turn(t) %><% } -%>
</div>
<input type="hidden" name="turns" value="<%= JSON.stringify(turns) %>">
<div class="bar asking"><textarea name="question" rows="2" required aria-label="Question" placeholder="Ask anything about what's in your buckets"><%= data.question %></textarea>
<button class="primary">Ask</button></div>
</form>
<% } -%>
<script src="<%= asset('/llm-search/live.js') %>" defer></script>
<script src="<%= asset('/llm-search/chat.js') %>" defer></script>
