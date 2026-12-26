<% const ui = require('ui'); const { at, sku } = data -%>
<%- include('problem') %>
<%- ui.lead('New checkouts of ', ui.html(`<strong>${ui.escape(sku.name || sku.key)}</strong>`), ' use it from then on. Subscriptions bought at an older price keep renewing at that one.') %>
<form method="post" class="settings" data-unsaved>
<% if (at.length > 1) { %><%- ui.select({ label: 'Processor', name: 'processor', value: data.processor, options: at.map((s) => ({ value: s.name, label: s.title })) }) %><% } else { %><input type="hidden" name="processor" value="<%= at[0].name %>"><% } -%>
<%- ui.input({ label: at.length > 1 ? 'Its id there' : `${at[0].title} ${at[0].label}`, name: 'price', value: data.price, required: true, error: data.wrong, placeholder: at.map((s) => s.placeholder).filter(Boolean).join(' or '), help: 'Make the price at the processor first: ' + (sku.kind === 'order' ? 'one that is paid once.' : 'one that renews.') }) %>
<%- ui.buttons(ui.button({ label: 'Add price', primary: true }), ui.button({ label: 'Cancel', href: data.back })) %>
</form>
