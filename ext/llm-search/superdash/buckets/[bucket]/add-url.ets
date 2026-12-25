<%
const { href } = require('buckets'), ui = require('ui')
const kinds = [['', 'Ask its server', 'It\'s a repository when the server says so, and a web page otherwise.'], ['git', 'Git repository', "Its default branch's text files and recent commits (no binaries, lockfiles, node_modules or vendor)."], ['page', 'Web page', "One document: the page's text (HTML as Markdown)."]]
-%>
<%- include('problem') %>
<form method="post" data-unsaved>
<%- include('sure', { name: data.url }) %>
<%- ui.input({ label: 'Address', name: 'url', type: 'url', required: true, value: data.url, placeholder: 'https://pocketone.dev/llms.txt or https://github.com/owner/repo', 'data-detect': '/_/llm-search/detect' }) %>
<%- ui.radios({ label: 'Read it as', name: 'kind', value: data.kind,
  options: kinds.map(([value, label, help]) => ({ value, label: [label, ui.html('<br>'), ui.muted(help)] })),
  help: ui.html('<span data-detected aria-live="polite"></span>') }) %>
<%- ui.select({ label: 'Read it again', name: 'every', value: data.every, options: [{ value: '', label: 'Only when I refresh it' }, { value: 'hour', label: 'Every hour' }, { value: 'day', label: 'Every day' }, { value: 'week', label: 'Every week' }] }) %>
<%- ui.buttons(ui.button({ label: data.question ? 'Replace' : 'Add', primary: true }), ui.button({ label: 'Cancel', href: href(data.b.name, 'add') })) %>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
