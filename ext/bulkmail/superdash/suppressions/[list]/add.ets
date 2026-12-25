<% const ui = require('ui'), { listHref } = require('../../_private/lists') -%>
<%- include('problem') %>
<form method="post">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<%- ui.buttons(ui.button({ label: data.list.name === 'topics' ? 'Unsubscribe' : 'Add address', primary: true }), ui.button({ label: 'Cancel', href: listHref(data.list) })) %>
</form>
