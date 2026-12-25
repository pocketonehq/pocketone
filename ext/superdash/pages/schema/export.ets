<% const ui = require('ui') -%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<% slot('actions', () => { %><%- ui.button({ label: 'Download as JSON', icon: 'download', primary: true, form: 'export', name: 'download', value: '1' }) %><% }) -%>
<p>The app's collections as JSON, without their records. You can import it in another app. OAuth2 providers are left out.</p>
<form id="export">
<input type="hidden" name="pick" value="1">
<fieldset><legend>Collections</legend>
<div data-needs-js hidden><%- ui.checkbox({ label: 'Select all', id: 'all', 'data-all': true }) %></div>
<div class="picks">
<% for (const c of data.collections) { -%>
<%- ui.checkbox({ label: c.name, name: 'id', id: 'id.' + c.id, value: c.id, checked: data.picked.includes(c.id) }) %>
<% } -%>
</div></fieldset>
<%- ui.buttons(ui.button({ label: 'Show the chosen ones', 'data-show': true })) %>
</form>
<section aria-label="Collections as JSON">
<%- ui.code(data.json, { lang: 'json', id: 'json' }) %>
</section>
<script src="<%= asset('/schema/export.js') %>" defer></script>
<%- include('code') %>
