<%# An extension's settings: data.settings, from settings.ts. All of these are optional:
    description: false   leaves out the introduction, on a page that has its own
    view: false          leaves out the button that opens what the settings make, such as /robots.txt
    more: ['key', ...]   these fields are behind "More options" -%>
<%
const { info, values, was } = data.settings, ui = require('ui'), errors = data.errors ?? {}
const more = info.fields.filter((f) => locals.more?.includes(f.key))
const fields = info.fields.filter((f) => !more.includes(f)), said = data.notices ?? []
if (info.viewPath && locals.view !== false) slot('actions', () => { %><%- ui.button({ label: 'Open ' + info.viewPath, icon: 'external-link', href: info.viewPath, target: '_blank' }) %><% }) -%>
<%- include('problem') %>
<% if (info.description && locals.description !== false) { %><%- ui.lead(info.description) %><% } -%>
<% if (info.readOnly) { %><p class="muted">Only the host can change these.</p><% } -%>
<%- include('notices', { quiet: true, notices: said.filter((n) => n.copy) }) %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= was %>">
<fieldset<% if (info.readOnly) { %> disabled<% } %>>
<%- include('inputs', { fields, values, errors }) %>
<% if (more.length) { %><details<% if (more.some((f) => errors[f.key])) { %> open<% } %>><summary>More options</summary>
<%- include('inputs', { fields: more, values, errors }) %>
</details><% } -%>
<%- include('notices', { quiet: true, notices: said.filter((n) => !n.copy) }) %>
<%- include('result') %>
<% if (!info.readOnly) { %><div class="bar"><%- ui.button({ label: 'Save', primary: true }) %><% if (info.testable) { %><%- ui.button({ label: 'Test', name: 'action', value: 'test', 'data-stay': true, 'data-show-if': info.testIf || undefined }) %><% } %></div><% } %>
</fieldset>
</form>
