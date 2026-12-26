<% const ui = require('ui') -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<fieldset><legend>What you sell</legend>
<%- include('skuform') %>
</fieldset>
<fieldset><legend>What it costs</legend>
<% if (data.priceFields.length) { -%>
<p>Make the price at the processor first, then copy its id here. You can also do this later.</p>
<%- include('inputs', { fields: data.priceFields, values: data.prices, errors: data.errors }) %>
<% } else { -%>
<p>The price is made at a payment processor. <a href="/_/billing/settings">Connect one</a>, then open this SKU again to add it.</p>
<% } -%>
</fieldset>
<%- ui.buttons(ui.button({ label: 'Add SKU', primary: true })) %>
</form>
