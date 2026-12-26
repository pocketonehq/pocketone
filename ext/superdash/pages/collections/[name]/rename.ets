<% const ui = require('ui') -%>
<%- include('problem') %>
<%- include('rename') %>
<form method="post" id="edit" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- ui.input({ label: 'New name', name: 'name', value: data.name, required: true, autofocus: true, autocomplete: 'off', error: data.errors.name,
  help: "It's in the address of the collection's API, so apps and code that use the old name stop working when you change it." }) %>
<%- ui.buttons(ui.button({ label: 'Rename', primary: !data.rename }), ui.button({ label: 'Cancel', href: require('../_private/records').href(data.c, 'schema'), 'data-back': true })) %>
</form>
