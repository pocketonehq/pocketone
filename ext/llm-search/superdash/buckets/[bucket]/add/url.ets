<%
const { href } = require('buckets'), ui = require('ui')
const kinds = [['', 'Whichever it is', 'Its server is asked whether the address is a repository.'], ['git', 'Git repository', "Its default branch's text files and recent commits (no binaries, lockfiles, node_modules or vendor)."], ['page', 'Web page', "One document: the page's text."]]
-%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('sure', { name: data.url }) %>
<%- ui.input({ label: 'Address', name: 'url', type: 'url', required: true, value: data.url, placeholder: 'https://', 'data-detect': '/_/llm-search/detect',
  help: ui.html('<span data-detected aria-live="polite">A web page, or a Git repository such as https://github.com/owner/repo.</span>') }) %>
<%- ui.select({ label: 'Read it again', name: 'every', value: data.every, options: [{ value: '', label: 'Only when I refresh it' }, { value: 'hour', label: 'Every hour' }, { value: 'day', label: 'Every day' }, { value: 'week', label: 'Every week' }] }) %>
<details<% if (data.kind) { %> open<% } %>><summary>More options</summary>
<%- ui.radios({ label: 'Read it as', name: 'kind', value: data.kind, options: kinds.map(([value, label, help]) => ({ value, label: [label, ui.html('<br>'), ui.muted(help)] })) }) %>
</details>
<%- ui.buttons(ui.button({ label: data.question ? 'Replace' : 'Add address', primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name), 'data-back': true })) %>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
