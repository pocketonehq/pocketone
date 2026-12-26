<%
const { num } = require('api'), ui = require('ui'), { collections, picked } = data
const system = (c) => c.system || c.name[0] === '_', own = collections.filter((c) => !system(c)), rest = collections.filter(system)
const ticks = (list) => ui.html('<div class="picks">' + list.map((c) => ui.checkbox({ label: c.name, name: 'id', id: 'id.' + c.id, value: c.id, checked: picked.includes(c.id) })).join('') + '</div>')
-%>
<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<%- ui.lead("The app's collections as a JSON file, to import in another app. Their records and OAuth2 providers aren't in it.") %>
<form id="export" class="settings">
<input type="hidden" name="pick" value="1">
<fieldset><legend>Collections</legend>
<div data-needs-js hidden><%- ui.checkbox({ label: 'All', id: 'all', 'data-all': true }) %></div>
<%- ticks(own) %>
<%- ui.details(['System collections ', ui.html(`<small data-system>${num(rest.filter((c) => picked.includes(c.id)).length)} of ${num(rest.length)} chosen</small>`)], ticks(rest)) %>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Download JSON', icon: 'download', primary: true, name: 'download', value: '1' }), ui.button({ label: 'Copy JSON', icon: 'copy', type: 'button', 'data-copy-from': 'json' })) %>
</form>
<details<% if (data.chosen) { %> open<% } %>><summary>Look at the JSON</summary>
<%- ui.button({ label: 'Show the chosen ones', form: 'export', 'data-show': true }) %>
<%- ui.code(data.json, { lang: 'json', id: 'json', copy: false }) %>
</details>
<script src="<%= asset('/schema/export.js') %>" defer></script>
<%- include('code') %>
