<%# What a page that asks first ends with: the button that does it, and a way back to cancel. ui.confirm's own Cancel
    closes a panel, and a page about a record goes back to the record inside it, unless closes. %>
<% const ui = require('ui'), { label, icon, danger, cancel, cancelLabel = 'Cancel', closes, fields = {} } = locals -%>
<form method="post" class="bar">
<% for (const [name, value] of Object.entries(fields)) { %><input type="hidden" name="<%= name %>" value="<%= value %>"><% } -%>
<% if (label) { %><%- ui.button({ label, icon, danger, primary: !danger }) %><% } -%>
<%- ui.button({ label: cancelLabel, href: cancel, 'data-back': closes }) %>
</form>
