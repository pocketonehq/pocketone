<% const ui = require('ui'), { listHref } = require('../../../_private/lists'), byTopic = data.list.name === 'topics' -%>
<% slot('actions', () => { %><%- ui.button({ label: byTopic ? 'Subscribe again' : 'Remove', icon: byTopic ? 'mail-check' : 'trash-2', href: `/_/bulkmail/suppressions/${data.list.name}/${data.r.id}/remove` }) %><% }) -%>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: 'Save', primary: true }), ui.button({ label: 'Cancel', href: listHref(data.list) })) %>
</form>
